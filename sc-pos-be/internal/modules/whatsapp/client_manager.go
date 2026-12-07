package whatsapp

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"sync"
	"time"

	_ "github.com/lib/pq"
	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func init() {
	// For whatsmeow to support PostgreSQL array types with lib/pq
	// But it actually doesn't use this config directly anymore. Let's just avoid it if possible.
	// We'll trust sqlstore handles it.
}

type ClientManager struct {
	container *sqlstore.Container
	clients   map[string]*whatsmeow.Client // map JID string to Client
	mu        sync.RWMutex
	log       waLog.Logger
	OnMessage func(receiverJID, senderJID, customerName, contentType, content, mediaURL string, timestamp time.Time)
	OnHistorySync func(receiverJID string, evt *events.HistorySync)
}

var managerInstance *ClientManager
var managerOnce sync.Once

// InitClientManager initializes the singleton WhatsApp client manager using the DB DSN
func InitClientManager(dbDSN string) (*ClientManager, error) {
	var err error
	managerOnce.Do(func() {
		dbLog := waLog.Stdout("Database", "WARN", true)
		container, e := sqlstore.New(context.Background(), "postgres", dbDSN, dbLog)
		if e != nil {
			err = fmt.Errorf("failed to connect whatsapp store: %w", e)
			return
		}
		
		managerInstance = &ClientManager{
			container: container,
			clients:   make(map[string]*whatsmeow.Client),
			log:       waLog.Stdout("WhatsAppClient", "INFO", true),
		}
		refreshWAVersion(managerInstance.log)
	})
	return managerInstance, err
}

// refreshWAVersion fetches the latest WhatsApp Web client version to avoid 405 Client outdated errors.
func refreshWAVersion(log waLog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	latestVer, err := whatsmeow.GetLatestVersion(ctx, http.DefaultClient)
	if err != nil {
		if log != nil {
			log.Warnf("Failed to fetch latest WhatsApp Web version: %v", err)
		}
		return
	}
	store.SetWAVersion(*latestVer)
	if log != nil {
		log.Infof("Updated WhatsApp Web client version to %s", latestVer.String())
	}
}

// GetClientManager returns the singleton instance
func GetClientManager() *ClientManager {
	return managerInstance
}

// GetClient retrieves the connected whatsmeow.Client for a given JID.
// If the device exists in store but isn't loaded, it loads and connects it.
func (cm *ClientManager) GetClient(jidStr string) (*whatsmeow.Client, error) {
	cm.mu.RLock()
	client, ok := cm.clients[jidStr]
	cm.mu.RUnlock()
	
	if ok {
		return client, nil
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	// Double-check
	client, ok = cm.clients[jidStr]
	if ok {
		return client, nil
	}

	jid, err := types.ParseJID(jidStr)
	if err != nil {
		return nil, fmt.Errorf("invalid jid: %v", err)
	}

	device, err := cm.container.GetDevice(context.Background(), jid)
	if err != nil || device == nil {
		// Device not found directly, maybe it has AD device specifier (e.g., :47).
		// Let's get all devices and find the one that matches ToNonAD().
		devices, getErr := cm.container.GetAllDevices(context.Background())
		if getErr == nil {
			for _, d := range devices {
				if d.ID.ToNonAD().String() == jid.ToNonAD().String() {
					device = d
					break
				}
			}
		}
	}
	
	if device == nil {
		return nil, fmt.Errorf("no device for JID %s", jidStr)
	}

	newClient := whatsmeow.NewClient(device, cm.log)
	cm.attachEventHandler(newClient)

	err = newClient.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect client: %w", err)
	}

	cm.clients[jidStr] = newClient
	return newClient, nil
}

// attachEventHandler registers message and history-sync listeners on a WhatsApp client.
func (cm *ClientManager) attachEventHandler(client *whatsmeow.Client) {
	client.AddEventHandler(func(evt interface{}) {
		switch v := evt.(type) {
		case *events.Message:
			if cm.OnMessage != nil && client.Store.ID != nil {
				jidStr := client.Store.ID.ToNonAD().String()

				content := ""
				contentType := "text"
				mediaURL := ""

				msg := v.Message
				if msg.GetConversation() != "" {
					content = msg.GetConversation()
				} else if msg.GetExtendedTextMessage() != nil {
					content = msg.GetExtendedTextMessage().GetText()
				} else if msg.GetImageMessage() != nil {
					contentType = "image"
					content = msg.GetImageMessage().GetCaption()
				} else if msg.GetDocumentMessage() != nil {
					contentType = "document"
					content = msg.GetDocumentMessage().GetTitle()
				} else if msg.GetVideoMessage() != nil {
					contentType = "video"
					content = msg.GetVideoMessage().GetCaption()
				} else if msg.GetAudioMessage() != nil {
					contentType = "audio"
				}

				if content == "" && contentType == "text" {
					return // Ignore unsupported or empty messages
				}
				if v.Info.IsFromMe || v.Info.Chat.Server == types.BroadcastServer {
					return // Skip outbound echoes and status broadcasts
				}

				chatJID := v.Info.Chat.ToNonAD().String()
				pushName := v.Info.PushName

				cm.OnMessage(jidStr, chatJID, pushName, contentType, content, mediaURL, v.Info.Timestamp)
			}

		case *events.HistorySync:
			if cm.OnHistorySync != nil && client.Store.ID != nil {
				jidStr := client.Store.ID.ToNonAD().String()
				cm.OnHistorySync(jidStr, v)
			}
		}
	})
}

// ConnectAllDevices loads and connects all previously paired devices in the store.
func (cm *ClientManager) ConnectAllDevices() {
	devices, err := cm.container.GetAllDevices(context.Background())
	if err != nil {
		cm.log.Warnf("Failed to load stored WhatsApp devices: %v", err)
		return
	}
	for _, d := range devices {
		if d.ID == nil {
			continue
		}
		jidStr := d.ID.ToNonAD().String()
		if _, err := cm.GetClient(jidStr); err != nil {
			cm.log.Warnf("Failed to auto-connect WhatsApp device %s: %v", jidStr, err)
		}
	}
}

// Disconnect removes the client from memory and disconnects it
func (cm *ClientManager) Disconnect(jidStr string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	if client, ok := cm.clients[jidStr]; ok {
		client.Disconnect()
		delete(cm.clients, jidStr)
	}
}

// StartNewSession creates a new device in store and returns a channel to receive the QR code string (base64 PNG)
// Once paired, the channel will close and the client will be connected.
func (cm *ClientManager) StartNewSession(ctx context.Context, onPaired func(jid string)) (<-chan string, error) {
	refreshWAVersion(cm.log)
	device := cm.container.NewDevice()
	client := whatsmeow.NewClient(device, cm.log)
	cm.attachEventHandler(client)

	if client.Store.ID != nil {
		return nil, fmt.Errorf("device already has an ID")
	}

	qrChan, err := client.GetQRChannel(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get QR channel: %w", err)
	}

	err = client.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to WhatsApp servers: %w", err)
	}

	outChan := make(chan string)

	go func() {
		defer close(outChan)
		send := func(val string) {
			select {
			case outChan <- val:
			case <-ctx.Done():
			}
		}
		for evt := range qrChan {
			if evt.Event == "code" {
				// Convert text QR to base64 PNG
				png, err := qrcode.Encode(evt.Code, qrcode.Medium, 256)
				if err != nil {
					cm.log.Errorf("failed to generate QR png: %v", err)
					continue
				}
				b64 := base64.StdEncoding.EncodeToString(png)
				send("data:image/png;base64," + b64)
			} else if evt.Event == "success" {
				// Pairing successful
				cm.mu.Lock()
				jid := client.Store.ID.ToNonAD().String()
				cm.clients[jid] = client
				cm.mu.Unlock()
				if onPaired != nil {
					onPaired(jid)
				}
				send("success")
				return
			} else if evt.Event == "timeout" {
				send("timeout")
				return
			} else if evt.Event == "error" {
				msg := "WhatsApp connection error"
				if evt.Error != nil {
					msg = evt.Error.Error()
				}
				send("error:" + msg)
				return
			}
		}
		// qrChan closed without success/timeout/error (e.g. 405 Client outdated / websocket EOF)
		send("error:WhatsApp connection closed before pairing (check server logs)")
	}()

	return outChan, nil
}

// DeleteSession logs out and removes a session from store
func (cm *ClientManager) DeleteSession(jidStr string) error {
	ctx := context.Background()
	cm.mu.Lock()
	client, ok := cm.clients[jidStr]
	cm.mu.Unlock()

	if ok {
		client.Logout(ctx)
		cm.mu.Lock()
		delete(cm.clients, jidStr)
		cm.mu.Unlock()
	} else {
		// Attempt to load and logout
		jid, err := types.ParseJID(jidStr)
		if err == nil {
			device, err := cm.container.GetDevice(ctx, jid)
			if err != nil || device == nil {
				devices, getErr := cm.container.GetAllDevices(ctx)
				if getErr == nil {
					for _, d := range devices {
						if d.ID.ToNonAD().String() == jid.ToNonAD().String() {
							device = d
							break
						}
					}
				}
			}
			
			if device != nil {
				client := whatsmeow.NewClient(device, cm.log)
				
				// CRITICAL: We must be connected to send the logout stanza to WhatsApp servers
				if !client.IsConnected() {
					err = client.Connect()
					if err == nil {
						// Small wait to ensure connection is ready before sending logout stanza
						time.Sleep(1 * time.Second)
					}
				}
				
				client.Logout(ctx)
			}
		}
	}
	return nil
}
