package database

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sc-pos/backend/internal/utils"
)

// RunMigrations executes the full schema setup from a clean slate.
// The SQL is idempotent (CREATE TABLE IF NOT EXISTS / CREATE INDEX IF NOT EXISTS)
// so it is safe to run on an empty database or on a database that already has
// some of the tables. The intended use after the audit-trail refactor is to drop
// the database and recreate it from scratch so the schema is coherent.
func RunMigrations() error {
	migrations := []string{
		createSchema,
		createIndexes,
		backfillCommissionOrgID,
		addItemDiscountType,
		addClinicSettingsMapsEmbed,
		addClinicSettingsFavicon,
		seedDefaultPermissions,
		seedRolePermissions,
		addConsumableFlag,
		addConsumableUsageLogs,
		addConsumablePermissions,
		addWhatsappTables,
		addOmnichannelTables,
		addServiceConsumableGroups,
		migrateCmsPagesTenantUnique,
	}

	for i, migration := range migrations {
		fmt.Printf("Running migration %d...\n", i+1)
		if _, err := DB.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}
	// ---------------------------------------------------------------------------
	// 5) NEW ALTER TABLES FOR APPOINTMENT REMINDERS
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`ALTER TABLE appointments ADD COLUMN IF NOT EXISTS reminder_sent_at TIMESTAMP;`); err != nil {
		return fmt.Errorf("failed to add reminder_sent_at to appointments: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 7) commission_eligible & commission_notes on transaction_items
	// Tracks whether a service item earns an OFFERING commission for the staff.
	// Default TRUE preserves backward compatibility for existing rows.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE transaction_items ADD COLUMN IF NOT EXISTS commission_eligible BOOLEAN NOT NULL DEFAULT TRUE;
		ALTER TABLE transaction_items ADD COLUMN IF NOT EXISTS commission_notes TEXT;
	`); err != nil {
		return fmt.Errorf("failed to add commission_eligible to transaction_items: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 6) NEW ALTER TABLES FOR WA INVOICE SETTINGS
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS wa_invoice_header_title VARCHAR(255);
		ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS wa_invoice_header_description TEXT;
		ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS wa_invoice_footer_text TEXT;
	`); err != nil {
		return fmt.Errorf("failed to add wa invoice settings: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 8) Offering commission rate columns on services table.
	//    Separates "handling" (doing the work) from "offering" (upselling).
	//    doctor_commission_type/value and therapist_commission_type/value already
	//    exist and will be repurposed as the HANDLING rate.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE services ADD COLUMN IF NOT EXISTS doctor_offering_commission_type   VARCHAR(20);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS doctor_offering_commission_value  DECIMAL(10, 2);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS therapist_offering_commission_type  VARCHAR(20);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS therapist_offering_commission_value DECIMAL(10, 2);
		-- offering_price: harga situasional saat pasien menerima penawaran offering dari terapis.
		-- Jika NULL, harga offering = base_price (tidak ada harga khusus offering).
		ALTER TABLE services ADD COLUMN IF NOT EXISTS offering_price DECIMAL(10, 2);
	`); err != nil {
		return fmt.Errorf("failed to add offering commission columns to services: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 9) commission_reason on commissions table.
	//    'handling' = PIC / mengerjakan tindakan (always generated when staff assigned).
	//    'offering' = terapis menawarkan dan pasien setuju (generated only when eligible).
	//    Data lama tidak perlu dimigrasikan — reason dibiarkan NULL.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE commissions ADD COLUMN IF NOT EXISTS commission_reason VARCHAR(20);
	`); err != nil {
		return fmt.Errorf("failed to add commission_reason to commissions: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 10) Commission rate columns on products table.
	//     Same structure as services: handling (existing PIC) + offering (upsell).
	//     doctor_commission_type/value   = handling rate for doctor
	//     therapist_commission_type/value = handling rate for therapist
	//     *_offering_*                   = offering rate (nullable = no offering commission)
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE products ADD COLUMN IF NOT EXISTS doctor_commission_type    VARCHAR(20);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS doctor_commission_value   DECIMAL(10, 2);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS therapist_commission_type   VARCHAR(20);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS therapist_commission_value  DECIMAL(10, 2);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS doctor_offering_commission_type    VARCHAR(20);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS doctor_offering_commission_value   DECIMAL(10, 2);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS therapist_offering_commission_type   VARCHAR(20);
		ALTER TABLE products ADD COLUMN IF NOT EXISTS therapist_offering_commission_value  DECIMAL(10, 2);
	`); err != nil {
		return fmt.Errorf("failed to add commission columns to products: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 11) Performance indexes for hot query paths.
	//     These cover the most frequent queries that were doing sequential scans:
	//       - GetByName / GetByNames (import, duplicate check) → LOWER(name) index
	//       - Patient search by name/phone → trigram or plain ILIKE support
	//       - Commission lookup by transaction_item_id → join during payment
	//       - Transaction items by service_id / product_id → reporting queries
	//     All use IF NOT EXISTS so they are safe to run repeatedly.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		-- Name lookup indexes (used by import + duplicate detection)
		-- Functional index on LOWER(name) speeds up WHERE LOWER(name) = LOWER($1) and IN (...)
		CREATE INDEX IF NOT EXISTS idx_products_name_lower
			ON products (LOWER(name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_services_name_lower
			ON services (LOWER(name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		-- Patient search: full_name + phone are the most common search fields.
		-- trigram (pg_trgm) would be ideal for ILIKE '%query%', but it requires
		-- the extension. We add plain indexes for exact/phone lookups instead,
		-- which cover the import duplicate-check path and phone-based search.
		CREATE INDEX IF NOT EXISTS idx_patients_name_lower
			ON patients (LOWER(full_name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_patients_phone
			ON patients (phone)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND phone IS NOT NULL;

		CREATE INDEX IF NOT EXISTS idx_patients_whatsapp
			ON patients (whatsapp)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND whatsapp IS NOT NULL;

		-- Staff search by name/email/phone
		CREATE INDEX IF NOT EXISTS idx_staff_name_lower
			ON staff (LOWER(full_name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_staff_email
			ON staff (LOWER(email))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND email IS NOT NULL;

		-- Commission lookup during payment processing
		-- WHERE staff_id = $1 AND transaction_item_id = $2 AND commission_reason = $3
		CREATE INDEX IF NOT EXISTS idx_commissions_item_reason
			ON commissions (transaction_item_id, commission_reason)
			WHERE deleted_at IS NULL;

		CREATE INDEX IF NOT EXISTS idx_commissions_staff_status
			ON commissions (staff_id, status)
			WHERE deleted_at IS NULL;

		-- Transaction items: filter by service_id / product_id (reporting, consumable lookup)
		CREATE INDEX IF NOT EXISTS idx_transaction_items_service
			ON transaction_items (service_id)
			WHERE service_id IS NOT NULL AND deleted_at IS NULL;

		CREATE INDEX IF NOT EXISTS idx_transaction_items_product
			ON transaction_items (product_id)
			WHERE product_id IS NOT NULL AND deleted_at IS NULL;

		-- Transaction items: filter by doctor_id / therapist_id (commission assignment)
		CREATE INDEX IF NOT EXISTS idx_transaction_items_doctor
			ON transaction_items (doctor_id)
			WHERE doctor_id IS NOT NULL AND deleted_at IS NULL;

		CREATE INDEX IF NOT EXISTS idx_transaction_items_therapist
			ON transaction_items (therapist_id)
			WHERE therapist_id IS NOT NULL AND deleted_at IS NULL;

		-- Products SKU lookup (used in product search + POS)
		CREATE INDEX IF NOT EXISTS idx_products_sku
			ON products (sku)
			WHERE deleted_at IS NULL AND sku IS NOT NULL;

		-- Transactions by date range (dashboard revenue reports)
		-- created_at is used as the transaction date in most dashboard queries
		CREATE INDEX IF NOT EXISTS idx_transactions_created_at
			ON transactions (created_at)
			WHERE deleted_at IS NULL;

		-- Commissions by transaction_id (cascade lookup when fetching transaction items)
		CREATE INDEX IF NOT EXISTS idx_commissions_transaction
			ON commissions (transaction_id)
			WHERE deleted_at IS NULL;
	`); err != nil {
		return fmt.Errorf("failed to add performance indexes: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 12) UNIQUE indexes for ON CONFLICT upsert (import fast path).
	//     These enable INSERT ... ON CONFLICT DO UPDATE so we don't need a
	//     separate SELECT before every INSERT during bulk import.
	//     Match key: (organization_id, LOWER(name)) for products/services,
	//                (organization_id, LOWER(full_name), COALESCE(phone,'')) for patients.
	//     Partial: only active, non-deleted rows participate in uniqueness.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS uq_products_org_name
			ON products (organization_id, LOWER(name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE UNIQUE INDEX IF NOT EXISTS uq_services_org_name
			ON services (organization_id, LOWER(name))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE UNIQUE INDEX IF NOT EXISTS uq_patients_org_name_phone
			ON patients (organization_id, LOWER(full_name), COALESCE(phone, ''))
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;
	`); err != nil {
		return fmt.Errorf("failed to add unique indexes for upsert: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 13) Migrate VARCHAR(36) ID columns to native UUID type.
	//     Older schemas used VARCHAR(36) for all UUID columns. The native UUID
	//     type is 16 bytes (vs 37 bytes for VARCHAR), gives better index
	//     performance, and enables gen_random_uuid() defaults.
	//
	//     This migration is idempotent: it only converts columns that are still
	//     VARCHAR(36). If the column is already UUID, the USING clause is skipped.
	//
	//     Strategy:
	//       1. Save all FK constraint definitions to a temp table
	//       2. Drop all FK constraints (so we can alter column types)
	//       3. Convert all VARCHAR(36) columns to UUID
	//       4. Recreate FK constraints from the saved definitions
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(migrateVarcharToUUID); err != nil {
		return fmt.Errorf("failed to migrate VARCHAR(36) to UUID: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 14) Add DEFAULT gen_random_uuid() to all primary key UUID columns.
	//     This is a safety net: if an INSERT omits the id field, PostgreSQL
	//     generates a UUIDv4 automatically instead of failing with NOT NULL.
	//     Normal application code always passes an explicit UUIDv7 from
	//     utils.NewUUID(), so this default is only used as a fallback.
	//     Idempotent: only sets default if the column doesn't already have one.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(addUuidDefaults); err != nil {
		return fmt.Errorf("failed to add UUID defaults: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 15) Visit notes table (medical records per visit).
	//     Captures pre-treatment diagnosis, post-treatment outcome, and
	//     follow-up recommendations. Independent of appointments — walk-in
	//     patients can have visit notes too.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(createVisitNotesTable); err != nil {
		return fmt.Errorf("failed to create visit_notes table: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 16) Add source column to appointments.
	//     "appointment" = booked via calendar (e.g. patient calls/WA, admin
	//                    schedules them for a future date/time)
	//     "walk_in"     = walk-in patient served immediately via "Layani Pasien"
	//     Walk-ins are excluded from the calendar view but appear in the queue.
	//     Idempotent — only adds the column if it doesn't exist.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE appointments ADD COLUMN IF NOT EXISTS source VARCHAR(20) DEFAULT 'appointment';
		-- Backfill: any existing appointment with notes starting 'Walk-in' is a walk-in
		UPDATE appointments SET source = 'walk_in' WHERE source = 'appointment' AND notes LIKE 'Walk-in%';
	`); err != nil {
		return fmt.Errorf("failed to add source column to appointments: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 17) Landing Page Redesign, Promotions & Skin Quiz tables/columns.
	//     - services: landing catalog metadata (prices stay internal/POS only)
	//     - appointments: booking_code, promo_code, quiz_submission_id
	//     - promotions: structured promo codes & active date windows
	//     - quiz_*: dynamic Skin Quiz questions, options, rules, submissions
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		ALTER TABLE services ADD COLUMN IF NOT EXISTS slug VARCHAR(120);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS subtitle VARCHAR(255);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS landing_category VARCHAR(60);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS icon_key VARCHAR(120);
		ALTER TABLE services ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE services ADD COLUMN IF NOT EXISTS show_on_landing BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE services ADD COLUMN IF NOT EXISTS sort_order INTEGER NOT NULL DEFAULT 0;

		CREATE UNIQUE INDEX IF NOT EXISTS idx_services_org_slug_unique
			ON services (organization_id, slug)
			WHERE slug IS NOT NULL AND deleted_at IS NULL;

		ALTER TABLE appointments ADD COLUMN IF NOT EXISTS booking_code VARCHAR(32);
		ALTER TABLE appointments ADD COLUMN IF NOT EXISTS promo_code VARCHAR(40);
		ALTER TABLE appointments ADD COLUMN IF NOT EXISTS quiz_submission_id UUID;

		CREATE UNIQUE INDEX IF NOT EXISTS idx_appointments_booking_code_unique
			ON appointments (booking_code)
			WHERE booking_code IS NOT NULL AND deleted_at IS NULL;
	`); err != nil {
		return fmt.Errorf("failed to add landing & online booking columns: %w", err)
	}

	if _, err := DB.Exec(createLandingFeatureTables); err != nil {
		return fmt.Errorf("failed to create promotions & skin quiz tables: %w", err)
	}

	if _, err := DB.Exec(migrateQuizScenariosSchema); err != nil {
		return fmt.Errorf("failed to add quiz_scenarios schema: %w", err)
	}

	if err := seedLandingPromotionsFromLegacyCMS(); err != nil {
		return fmt.Errorf("failed to seed promotions from legacy cms: %w", err)
	}

	if err := seedOrMigrateQuizScenarios(); err != nil {
		return fmt.Errorf("failed to seed/migrate quiz scenarios: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 18) Composite & hot-path indexes for multi-tenant queries
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(createCompositePerformanceIndexes); err != nil {
		return fmt.Errorf("failed to add composite performance indexes: %w", err)
	}

	// ---------------------------------------------------------------------------
	// 19) Trigram (pg_trgm) + composite indexes for fast patient search and
	//     1-month scoped transaction/commission/appointment queries.
	// ---------------------------------------------------------------------------
	if _, err := DB.Exec(`
		CREATE EXTENSION IF NOT EXISTS pg_trgm;

		CREATE INDEX IF NOT EXISTS idx_patients_full_name_trgm
			ON patients USING gin (full_name gin_trgm_ops)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_patients_phone_trgm
			ON patients USING gin (phone gin_trgm_ops)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND phone IS NOT NULL;

		CREATE INDEX IF NOT EXISTS idx_patients_whatsapp_trgm
			ON patients USING gin (whatsapp gin_trgm_ops)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND whatsapp IS NOT NULL;

		CREATE INDEX IF NOT EXISTS idx_patients_code_trgm
			ON patients USING gin (patient_code gin_trgm_ops)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_patients_org_name
			ON patients (organization_id, full_name)
			WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

		CREATE INDEX IF NOT EXISTS idx_transactions_org_created_at
			ON transactions (organization_id, created_at DESC)
			WHERE deleted_at IS NULL;

		CREATE INDEX IF NOT EXISTS idx_commissions_org_created_at
			ON commissions (organization_id, created_at DESC)
			WHERE deleted_at IS NULL;

		CREATE INDEX IF NOT EXISTS idx_appointments_org_scheduled
			ON appointments (organization_id, scheduled_at)
			WHERE deleted_at IS NULL;
	`); err != nil {
		return fmt.Errorf("failed to add trigram and composite indexes: %w", err)
	}

	return nil
}

type legacyCmsPromotion struct {
	Title           string  `json:"title"`
	Description     *string `json:"description"`
	BannerImageURL  *string `json:"banner_image_url"`
	StartDate       string  `json:"start_date"`
	EndDate         string  `json:"end_date"`
	TermsConditions *string `json:"terms_conditions"`
	IsActive        *bool   `json:"is_active"`
}

func parseLegacyPromoDate(raw string, endOfDay bool, fallback time.Time) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return fallback
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return utils.ToJakarta(t)
	}
	if len(s) >= 10 {
		if d, err := time.ParseInLocation("2006-01-02", s[:10], utils.JakartaLocation); err == nil {
			if endOfDay {
				return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, utils.JakartaLocation)
			}
			return d
		}
	}
	return fallback
}

// seedLandingPromotionsFromLegacyCMS backfills structured promotions from
// legacy cms_pages (page_id='promotions') once per organization when its
// promotions table is still empty.
func seedLandingPromotionsFromLegacyCMS() error {
	rows, err := DB.Query(`
		SELECT organization_id, data
		FROM cms_pages
		WHERE page_id = 'promotions'
		  AND organization_id IS NOT NULL
		  AND deleted_at IS NULL
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type orgCmsData struct {
		orgID string
		raw   []byte
	}
	var entries []orgCmsData
	for rows.Next() {
		var item orgCmsData
		if err := rows.Scan(&item.orgID, &item.raw); err != nil {
			return err
		}
		entries = append(entries, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	now := utils.ToJakarta(time.Now())
	for _, entry := range entries {
		var existingCount int
		if err := DB.QueryRow(`
			SELECT COUNT(*) FROM promotions
			WHERE organization_id = $1 AND deleted_at IS NULL
		`, entry.orgID).Scan(&existingCount); err != nil {
			return err
		}
		if existingCount > 0 {
			continue
		}

		var legacyItems []legacyCmsPromotion
		if err := json.Unmarshal(entry.raw, &legacyItems); err != nil || len(legacyItems) == 0 {
			continue
		}

		for i, p := range legacyItems {
			title := strings.TrimSpace(p.Title)
			if title == "" {
				continue
			}
			code := "SHASI20"
			if i > 0 {
				code = fmt.Sprintf("SHASI%d", 20+i)
			}
			startsAt := parseLegacyPromoDate(p.StartDate, false, now)
			endsAt := parseLegacyPromoDate(p.EndDate, true, now.AddDate(0, 1, 0))
			if endsAt.Before(startsAt) {
				endsAt = startsAt.AddDate(0, 1, 0)
			}
			isActive := true
			if p.IsActive != nil {
				isActive = *p.IsActive
			}
			subtitle := "Penawaran Spesial Klinik"

			if _, err := DB.Exec(`
				INSERT INTO promotions (
					id, title, subtitle, description, banner_image_url, terms_conditions,
					promo_code, discount_type, discount_value, starts_at, ends_at,
					is_active, organization_id, created_at, updated_at
				) VALUES (
					$1, $2, $3, $4, $5, $6,
					$7, 'percentage', 20, $8, $9,
					$10, $11, NOW(), NOW()
				)
				ON CONFLICT DO NOTHING
			`, utils.NewUUID(), title, subtitle, p.Description, p.BannerImageURL, p.TermsConditions,
				code, startsAt, endsAt, isActive, entry.orgID); err != nil {
				return err
			}
		}
	}
	return nil
}

// seedOrMigrateQuizScenarios ensures every active organization has at least one
// quiz_scenarios container. Existing unlinked quiz_questions/rules are attached
// to a default active scenario; organizations with no quiz data yet get a
// tailored scenario generated from their active services (and those services
// have show_on_landing enabled automatically).
func seedOrMigrateQuizScenarios() error {
	orgRows, err := DB.Query(`
		SELECT id FROM organizations
		WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true
	`)
	if err != nil {
		return err
	}
	defer orgRows.Close()

	var orgIDs []string
	for orgRows.Next() {
		var id string
		if err := orgRows.Scan(&id); err != nil {
			return err
		}
		orgIDs = append(orgIDs, id)
	}
	if err := orgRows.Err(); err != nil {
		return err
	}

	for _, orgID := range orgIDs {
		var orphanQCount, orphanRCount int
		if err := DB.QueryRow(`
			SELECT COUNT(*) FROM quiz_questions
			WHERE organization_id = $1 AND scenario_id IS NULL AND deleted_at IS NULL
		`, orgID).Scan(&orphanQCount); err != nil {
			return err
		}
		if err := DB.QueryRow(`
			SELECT COUNT(*) FROM quiz_recommendation_rules
			WHERE organization_id = $1 AND scenario_id IS NULL AND deleted_at IS NULL
		`, orgID).Scan(&orphanRCount); err != nil {
			return err
		}

		// Query active services for this organization
		svcRows, err := DB.Query(`
			SELECT s.id, s.name, COALESCE(c.name, ''), COALESCE(s.description, ''), COALESCE(s.duration_minutes, 60)
			FROM services s
			LEFT JOIN service_categories c ON c.id = s.category_id
			WHERE s.organization_id = $1
			  AND s.deleted_at IS NULL
			  AND COALESCE(s.is_active, true) = true
			ORDER BY s.name ASC
		`, orgID)
		if err != nil {
			return err
		}

		var services []utils.QuizServiceInput
		for svcRows.Next() {
			var item utils.QuizServiceInput
			if err := svcRows.Scan(&item.ID, &item.Name, &item.CategoryName, &item.Description, &item.DurationMinutes); err != nil {
				svcRows.Close()
				return err
			}
			services = append(services, item)
		}
		svcRows.Close()
		if err := svcRows.Err(); err != nil {
			return err
		}

		// Case 1: Wrap any orphan questions/rules without scenario_id into Scenario Utama
		if orphanQCount > 0 || orphanRCount > 0 {
			willGenerateServiceScenarios := orphanRCount == 0 && len(services) > 0
			scenarioID := utils.NewUUID()
			if _, err := DB.Exec(`
				INSERT INTO quiz_scenarios (id, name, description, is_active, organization_id, created_at, updated_at)
				VALUES ($1, 'Scenario Utama', 'Scenario quiz yang sudah ada sebelumnya.', $2, $3, NOW(), NOW())
			`, scenarioID, !willGenerateServiceScenarios, orgID); err != nil {
				return err
			}
			if _, err := DB.Exec(`
				UPDATE quiz_questions SET scenario_id = $1
				WHERE organization_id = $2 AND scenario_id IS NULL
			`, scenarioID, orgID); err != nil {
				return err
			}
			if _, err := DB.Exec(`
				UPDATE quiz_recommendation_rules SET scenario_id = $1
				WHERE organization_id = $2 AND scenario_id IS NULL
			`, scenarioID, orgID); err != nil {
				return err
			}
		}

		if len(services) == 0 {
			var existingScenarios int
			if err := DB.QueryRow(`
				SELECT COUNT(*) FROM quiz_scenarios
				WHERE organization_id = $1 AND deleted_at IS NULL
			`, orgID).Scan(&existingScenarios); err != nil {
				return err
			}
			if existingScenarios > 0 {
				continue
			}
		}

		// Check if the organization already has an active scenario that actually contains rules.
		// Note: if only the older v1 auto-generated scenario is active and the new
		// v2 "Konsultasi Lengkap — Wajah, Tubuh & Kaki" hasn't been seeded yet, we
		// upgrade the active default to the improved v2 scenario without deleting old ones.
		var activeRuleScenarios int
		if err := DB.QueryRow(`
			SELECT COUNT(DISTINCT sc.id)
			FROM quiz_scenarios sc
			JOIN quiz_recommendation_rules r ON r.scenario_id = sc.id AND r.deleted_at IS NULL AND r.is_active = true
			WHERE sc.organization_id = $1
			  AND sc.deleted_at IS NULL
			  AND sc.is_active = true
			  AND sc.name <> 'Konsultasi Lengkap — Semua Layanan Klinik'
			  AND sc.name <> 'Scenario Rekomendasi Layanan Klinik'
		`, orgID).Scan(&activeRuleScenarios); err != nil {
			return err
		}

		var activePromoCode string
		_ = DB.QueryRow(`
			SELECT promo_code FROM promotions
			WHERE organization_id = $1 AND deleted_at IS NULL AND is_active = true
			ORDER BY created_at DESC LIMIT 1
		`, orgID).Scan(&activePromoCode)

		plans := utils.BuildMultiScenarioQuizPlans(services)
		for _, plan := range plans {
			var exists bool
			if err := DB.QueryRow(`
				SELECT EXISTS(
					SELECT 1 FROM quiz_scenarios
					WHERE organization_id = $1 AND LOWER(name) = LOWER($2) AND deleted_at IS NULL
				)
			`, orgID, plan.ScenarioName).Scan(&exists); err != nil {
				return err
			}
			if exists {
				continue
			}

			shouldActivate := plan.ActivateByDefault && activeRuleScenarios == 0
			if shouldActivate {
				if _, err := DB.Exec(`
					UPDATE quiz_scenarios SET is_active = false, updated_at = NOW()
					WHERE organization_id = $1 AND deleted_at IS NULL
				`, orgID); err != nil {
					return err
				}
				activeRuleScenarios = 1
			}

			scenarioID := utils.NewUUID()
			if _, err := DB.Exec(`
				INSERT INTO quiz_scenarios (id, name, description, is_active, organization_id, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			`, scenarioID, plan.ScenarioName, plan.ScenarioDescription, shouldActivate, orgID); err != nil {
				return err
			}

			for _, q := range plan.Questions {
				qID := utils.NewUUID()
				if _, err := DB.Exec(`
					INSERT INTO quiz_questions (
						id, scenario_id, step_order, question_text, subtitle, is_active, organization_id, created_at, updated_at
					) VALUES ($1, $2, $3, $4, $5, true, $6, NOW(), NOW())
				`, qID, scenarioID, q.StepOrder, q.QuestionText, q.Subtitle, orgID); err != nil {
					return err
				}
				for _, opt := range q.Options {
					if _, err := DB.Exec(`
						INSERT INTO quiz_options (
							id, question_id, label, description, tag_key, sort_order, created_at, updated_at
						) VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
					`, utils.NewUUID(), qID, opt.Label, opt.Description, opt.TagKey, opt.SortOrder); err != nil {
						return err
					}
				}
			}

			for _, rule := range plan.Rules {
				tagsJSON, _ := json.Marshal(rule.RequiredTags)
				var promoVal interface{}
				if activePromoCode != "" {
					promoVal = activePromoCode
				}
				if _, err := DB.Exec(`
					INSERT INTO quiz_recommendation_rules (
						id, scenario_id, name, priority, required_tags, recommended_service_id,
						custom_headline, custom_reason, promo_code, is_fallback, is_active,
						organization_id, created_at, updated_at
					) VALUES (
						$1, $2, $3, $4, $5, $6,
						$7, $8, $9, $10, true,
						$11, NOW(), NOW()
					)
				`, utils.NewUUID(), scenarioID, rule.Name, rule.Priority, string(tagsJSON), rule.RecommendedServiceID,
					rule.CustomHeadline, rule.CustomReason, promoVal, rule.IsFallback, orgID); err != nil {
					return err
				}

				if _, err := DB.Exec(`
					UPDATE services
					SET show_on_landing = true,
					    landing_category = COALESCE(NULLIF(landing_category, ''), $1),
					    subtitle = COALESCE(NULLIF(subtitle, ''), $2),
					    updated_at = NOW()
					WHERE id = $3 AND organization_id = $4 AND deleted_at IS NULL
				`, rule.LandingCategory, rule.DefaultSubtitle, rule.RecommendedServiceID, orgID); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

const createCompositePerformanceIndexes = `
-- Auth / Org / RBAC hot path (runs on every authenticated request)
CREATE INDEX IF NOT EXISTS idx_org_members_org_user_active
	ON organization_members (org_id, user_id)
	WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX IF NOT EXISTS idx_user_permissions_user_org
	ON user_permissions (user_id, org_id);

-- Appointments: calendar, queue, patient history, reminder job & quiz conversion
CREATE INDEX IF NOT EXISTS idx_appointments_org_scheduled
	ON appointments (organization_id, scheduled_at)
	WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_patient_scheduled
	ON appointments (patient_id, scheduled_at DESC)
	WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_reminder_pending
	ON appointments (scheduled_at)
	WHERE status = 'scheduled' AND reminder_sent_at IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_appointments_org_quiz
	ON appointments (organization_id)
	WHERE quiz_submission_id IS NOT NULL AND deleted_at IS NULL;

-- Transactions & Dashboard revenue reports
CREATE INDEX IF NOT EXISTS idx_transactions_org_created
	ON transactions (organization_id, created_at DESC)
	WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_org_paid_created
	ON transactions (organization_id, created_at DESC)
	WHERE payment_status = 'paid' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_patient_created
	ON transactions (patient_id, created_at DESC)
	WHERE deleted_at IS NULL AND patient_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_transaction_items_tx_active
	ON transaction_items (transaction_id)
	WHERE deleted_at IS NULL;

-- Patients, Services, Products (tenant-scoped list, sort & public landing catalog)
CREATE INDEX IF NOT EXISTS idx_patients_org_name
	ON patients (organization_id, full_name)
	WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX IF NOT EXISTS idx_services_org_landing
	ON services (organization_id, COALESCE(sort_order, 0), name)
	WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true AND COALESCE(show_on_landing, false) = true;
CREATE INDEX IF NOT EXISTS idx_services_org_name
	ON services (organization_id, name)
	WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;
CREATE INDEX IF NOT EXISTS idx_products_org_name
	ON products (organization_id, name)
	WHERE deleted_at IS NULL AND COALESCE(is_active, true) = true;

-- Commissions, Stock Movements & Consumable Usage Logs
CREATE INDEX IF NOT EXISTS idx_commissions_org_created
	ON commissions (organization_id, created_at DESC)
	WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_stock_movements_org_created
	ON stock_movements (organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_consumable_usage_org_created
	ON consumable_usage_logs (organization_id, created_at DESC);

-- Omnichannel chat (inbox sort, webhook lookup & message thread pagination)
CREATE INDEX IF NOT EXISTS idx_omni_conversations_org_last_msg
	ON omni_conversations (organization_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS idx_omni_conversations_lookup
	ON omni_conversations (organization_id, platform, customer_identifier);
CREATE INDEX IF NOT EXISTS idx_omni_messages_conv_ts
	ON omni_messages (conversation_id, timestamp DESC);
`

const createLandingFeatureTables = `
CREATE TABLE IF NOT EXISTS promotions (
	id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	title            VARCHAR(160) NOT NULL,
	subtitle         VARCHAR(255),
	description      TEXT,
	banner_image_url TEXT,
	terms_conditions TEXT,
	promo_code       VARCHAR(40) NOT NULL,
	discount_type    VARCHAR(20) NOT NULL DEFAULT 'percentage',
	discount_value   DECIMAL(15,2) NOT NULL DEFAULT 0,
	starts_at        TIMESTAMP NOT NULL,
	ends_at          TIMESTAMP NOT NULL,
	is_active        BOOLEAN NOT NULL DEFAULT TRUE,
	organization_id  UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_by       UUID REFERENCES users(id),
	updated_by       UUID REFERENCES users(id),
	deleted_at       TIMESTAMP,
	created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_promotions_org_code_unique
	ON promotions(organization_id, UPPER(promo_code))
	WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_promotions_window
	ON promotions(organization_id, is_active, starts_at, ends_at)
	WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_scenarios (
	id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name            VARCHAR(120) NOT NULL,
	description     TEXT,
	is_active       BOOLEAN NOT NULL DEFAULT FALSE,
	organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_by      UUID REFERENCES users(id),
	updated_by      UUID REFERENCES users(id),
	deleted_at      TIMESTAMP,
	created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_scenarios_org_active
	ON quiz_scenarios(organization_id, is_active)
	WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_questions (
	id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	step_order      INTEGER NOT NULL,
	question_text   VARCHAR(255) NOT NULL,
	subtitle        VARCHAR(255),
	is_active       BOOLEAN NOT NULL DEFAULT TRUE,
	organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_by      UUID REFERENCES users(id),
	updated_by      UUID REFERENCES users(id),
	deleted_at      TIMESTAMP,
	created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_questions_org_order
	ON quiz_questions(organization_id, is_active, step_order)
	WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_options (
	id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	question_id UUID NOT NULL REFERENCES quiz_questions(id) ON DELETE CASCADE,
	label       VARCHAR(120) NOT NULL,
	description VARCHAR(255),
	icon_name   VARCHAR(50),
	tag_key     VARCHAR(60) NOT NULL,
	sort_order  INTEGER NOT NULL DEFAULT 0,
	created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_options_question_sort
	ON quiz_options(question_id, sort_order);

CREATE TABLE IF NOT EXISTS quiz_recommendation_rules (
	id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name                   VARCHAR(120) NOT NULL,
	priority               INTEGER NOT NULL DEFAULT 100,
	required_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
	recommended_service_id UUID NOT NULL REFERENCES services(id) ON DELETE RESTRICT,
	custom_headline        VARCHAR(200) NOT NULL,
	custom_reason          TEXT NOT NULL,
	promo_code             VARCHAR(40),
	is_fallback            BOOLEAN NOT NULL DEFAULT FALSE,
	is_active              BOOLEAN NOT NULL DEFAULT TRUE,
	organization_id        UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_by             UUID REFERENCES users(id),
	updated_by             UUID REFERENCES users(id),
	deleted_at             TIMESTAMP,
	created_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_rules_org_active
	ON quiz_recommendation_rules(organization_id, is_active, priority)
	WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS quiz_submissions (
	id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	session_token          VARCHAR(120),
	selected_tags          JSONB NOT NULL DEFAULT '[]'::jsonb,
	matched_rule_id        UUID REFERENCES quiz_recommendation_rules(id) ON DELETE SET NULL,
	recommended_service_id UUID REFERENCES services(id) ON DELETE SET NULL,
	organization_id        UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_quiz_submissions_org_created
	ON quiz_submissions(organization_id, created_at DESC);
`

const migrateQuizScenariosSchema = `
ALTER TABLE quiz_questions ADD COLUMN IF NOT EXISTS scenario_id UUID REFERENCES quiz_scenarios(id) ON DELETE CASCADE;
ALTER TABLE quiz_recommendation_rules ADD COLUMN IF NOT EXISTS scenario_id UUID REFERENCES quiz_scenarios(id) ON DELETE CASCADE;
ALTER TABLE quiz_submissions ADD COLUMN IF NOT EXISTS scenario_id UUID REFERENCES quiz_scenarios(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_quiz_questions_scenario ON quiz_questions(scenario_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_quiz_rules_scenario ON quiz_recommendation_rules(scenario_id) WHERE deleted_at IS NULL;
`

// createVisitNotesTable creates the visit_notes table for medical records.
// Idempotent (CREATE TABLE IF NOT EXISTS).
const createVisitNotesTable = `
CREATE TABLE IF NOT EXISTS visit_notes (
	id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	patient_id               UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
	appointment_id           UUID REFERENCES appointments(id) ON DELETE SET NULL,
	visit_date               TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	diagnosis                TEXT,
	patient_condition_before TEXT,
	treatment_performed      TEXT,
	treatment_outcome        TEXT,
	follow_up_notes          TEXT,
	next_visit_recommended   TIMESTAMP,
	doctor_id                UUID REFERENCES staff(id),
	organization_id          UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	created_by               UUID REFERENCES users(id),
	updated_by               UUID REFERENCES users(id),
	deleted_at               TIMESTAMP,
	created_at               TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at               TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_visit_notes_patient ON visit_notes(patient_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_org     ON visit_notes(organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_date    ON visit_notes(visit_date DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_doctor  ON visit_notes(doctor_id) WHERE deleted_at IS NULL AND doctor_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_visit_notes_appt    ON visit_notes(appointment_id) WHERE appointment_id IS NOT NULL;
`

// addUuidDefaults adds DEFAULT gen_random_uuid() to all UUID primary key
// columns that don't already have a default. This is a safety net so INSERTs
// that omit the id field get a valid UUID instead of a NOT NULL violation.
const addUuidDefaults = `
DO $$
DECLARE
    pk_col RECORD;
BEGIN
    FOR pk_col IN
        SELECT
            cl.relname AS table_name,
            att.attname AS column_name
        FROM pg_index idx
        JOIN pg_class cl ON cl.oid = idx.indrelid
        JOIN pg_attribute att ON att.attrelid = cl.oid AND att.attnum = ANY(idx.indkey)
        JOIN pg_namespace ns ON ns.oid = cl.relnamespace
        WHERE idx.indisprimary = true
          AND ns.nspname = 'public'
          AND format_type(att.atttypid, att.atttypmod) = 'uuid'
          AND att.atthasdef = false  -- only if no default exists yet
    LOOP
        EXECUTE format(
            'ALTER TABLE %I ALTER COLUMN %I SET DEFAULT gen_random_uuid()',
            pk_col.table_name, pk_col.column_name
        );
    END LOOP;
END $$;
`

// migrateVarcharToUUID converts all VARCHAR(36) columns to native UUID type.
//
// This is a dynamic migration that:
//  1. Saves all foreign key constraints to a temp table
//  2. Drops all FK constraints (so columns can be altered)
//  3. Finds all VARCHAR(36) columns and converts them to UUID
//  4. Recreates all FK constraints from the saved definitions
//
// It is idempotent — if columns are already UUID, nothing happens.
const migrateVarcharToUUID = `
DO $$
DECLARE
    col_record RECORD;
    fk_record RECORD;
    fk_count INTEGER;
BEGIN
    -- Step 0: Check if there are any VARCHAR(36) columns left to convert.
    SELECT COUNT(*) INTO fk_count
    FROM information_schema.columns
    WHERE data_type = 'character varying' AND character_maximum_length = 36
      AND table_schema = 'public';

    IF fk_count = 0 THEN
        -- Already migrated, nothing to do.
        RETURN;
    END IF;

    -- Step 1: Save all FK constraint definitions to a temp table.
    -- We store the constraint name, source table, and the full ALTER TABLE
    -- statement needed to recreate it.
    CREATE TEMP TABLE IF NOT EXISTS _saved_fks AS
    SELECT
        con.conname AS constraint_name,
        cl.relname AS table_name,
        pg_get_constraintdef(con.oid) AS constraint_def
    FROM pg_constraint con
    JOIN pg_class cl ON cl.oid = con.conrelid
    WHERE con.contype = 'f'
      AND cl.relnamespace = 'public'::regnamespace;

    -- Step 2: Drop all FK constraints.
    FOR fk_record IN SELECT * FROM _saved_fks LOOP
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT IF EXISTS %I',
                        fk_record.table_name, fk_record.constraint_name);
    END LOOP;

    -- Step 3: Convert all VARCHAR(36) columns to UUID.
    -- We use USING column::uuid to cast the existing string data.
    -- This works because all existing IDs are valid UUID strings.
    FOR col_record IN
        SELECT table_name, column_name
        FROM information_schema.columns
        WHERE data_type = 'character varying'
          AND character_maximum_length = 36
          AND table_schema = 'public'
        ORDER BY table_name, column_name
    LOOP
        EXECUTE format('ALTER TABLE %I ALTER COLUMN %I TYPE UUID USING %I::uuid',
                        col_record.table_name,
                        col_record.column_name,
                        col_record.column_name);
    END LOOP;

    -- Step 4: Recreate all FK constraints.
    FOR fk_record IN SELECT * FROM _saved_fks LOOP
        EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I %s',
                        fk_record.table_name,
                        fk_record.constraint_name,
                        fk_record.constraint_def);
    END LOOP;

    -- Cleanup temp table.
    DROP TABLE IF EXISTS _saved_fks;
END $$;
`

const createSchema = `
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ── Auth / identity ───────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	email VARCHAR(255) UNIQUE NOT NULL,
	password VARCHAR(255) NOT NULL,
	role VARCHAR(50) NOT NULL,
	full_name VARCHAR(255) NOT NULL DEFAULT '',
	avatar_url TEXT,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ── SaaS multi-tenant / RBAC ──────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS organizations (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name VARCHAR(255) NOT NULL,
	slug VARCHAR(100) UNIQUE NOT NULL,
	description TEXT,
	logo_url TEXT,
	is_active BOOLEAN DEFAULT true,
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS organization_members (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	org_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	role VARCHAR(50) NOT NULL DEFAULT 'cashier',
	is_active BOOLEAN DEFAULT true,
	joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(org_id, user_id)
);

CREATE TABLE IF NOT EXISTS permissions (
	id VARCHAR(100) PRIMARY KEY,
	resource VARCHAR(50) NOT NULL,
	action VARCHAR(50) NOT NULL,
	description TEXT,
	UNIQUE(resource, action)
);

CREATE TABLE IF NOT EXISTS role_permissions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	role VARCHAR(50) NOT NULL,
	permission_id VARCHAR(100) NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
	UNIQUE(role, permission_id)
);

CREATE TABLE IF NOT EXISTS user_permissions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	org_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
	permission_id VARCHAR(100) NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
	granted_by UUID REFERENCES users(id),
	granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(user_id, org_id, permission_id)
);

-- ── Service catalog ───────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS service_categories (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name VARCHAR(255) NOT NULL,
	description TEXT,
	is_active BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS services (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name VARCHAR(255) NOT NULL,
	category_id UUID REFERENCES service_categories(id),
	description TEXT,
	duration_minutes INTEGER DEFAULT 30,
	base_price DECIMAL(10, 2) NOT NULL,
	doctor_commission_type VARCHAR(20),
	doctor_commission_value DECIMAL(10, 2),
	therapist_commission_type VARCHAR(20),
	therapist_commission_value DECIMAL(10, 2),
	requires_doctor BOOLEAN DEFAULT false,
	is_active BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ── Product catalog ───────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS product_categories (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name VARCHAR(100) NOT NULL,
	description TEXT,
	is_active BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	name VARCHAR(255) NOT NULL,
	category VARCHAR(100),
	sku VARCHAR(100) UNIQUE,
	supplier VARCHAR(255),
	purchase_price DECIMAL(10, 2),
	selling_price DECIMAL(10, 2),
	current_stock INTEGER DEFAULT 0,
	minimum_stock INTEGER DEFAULT 5,
	unit VARCHAR(50),
	expiry_date DATE,
	is_active BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ── Staff and patients ──────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS staff (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	user_id UUID UNIQUE REFERENCES users(id),
	full_name VARCHAR(255) NOT NULL,
	role VARCHAR(50) NOT NULL,
	phone VARCHAR(20),
	email VARCHAR(255),
	specialization VARCHAR(255),
	is_active BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS patients (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	patient_code VARCHAR(50) UNIQUE NOT NULL,
	full_name VARCHAR(255) NOT NULL,
	photo_url TEXT,
	date_of_birth DATE,
	gender VARCHAR(20),
	phone VARCHAR(20),
	whatsapp VARCHAR(20),
	email VARCHAR(255),
	address TEXT,
	allergy_history TEXT,
	medical_conditions TEXT,
	skin_type VARCHAR(50),
	notes TEXT,
	tags TEXT[],
	is_active BOOLEAN DEFAULT true,
	reminder_opt_in BOOLEAN DEFAULT true,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ── Appointments and transactions ─────────────────────────────────────────

CREATE TABLE IF NOT EXISTS appointments (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	patient_id UUID NOT NULL REFERENCES patients(id),
	service_id UUID NOT NULL REFERENCES services(id),
	doctor_id UUID REFERENCES staff(id),
	therapist_id UUID REFERENCES staff(id),
	scheduled_at TIMESTAMP NOT NULL,
	duration_minutes INTEGER,
	status VARCHAR(50) DEFAULT 'scheduled',
	source VARCHAR(20) DEFAULT 'appointment',
	notes TEXT,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transactions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	transaction_code VARCHAR(50) UNIQUE NOT NULL,
	appointment_id UUID REFERENCES appointments(id),
	patient_id UUID REFERENCES patients(id),
	subtotal DECIMAL(10, 2) NOT NULL DEFAULT 0,
	discount_amount DECIMAL(10, 2),
	discount_type VARCHAR(50),
	total_amount DECIMAL(10, 2) NOT NULL,
	tax_amount DECIMAL(10, 2) DEFAULT 0,
	payment_method VARCHAR(50),
	payment_status VARCHAR(50) DEFAULT 'pending',
	notes TEXT,
	paid_at TIMESTAMP,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transaction_items (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	transaction_id UUID NOT NULL REFERENCES transactions(id),
	item_type VARCHAR(50) NOT NULL DEFAULT 'service',
	service_id UUID REFERENCES services(id),
	product_id UUID REFERENCES products(id),
	quantity INTEGER DEFAULT 1,
	unit_price DECIMAL(10, 2) NOT NULL,
	discount_amount DECIMAL(10, 2),
	discount_type VARCHAR(50),
	total_price DECIMAL(10, 2) NOT NULL,
	doctor_id UUID REFERENCES staff(id),
	therapist_id UUID REFERENCES staff(id),
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS commissions (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	staff_id UUID NOT NULL REFERENCES staff(id),
	staff_role VARCHAR(50) NOT NULL,
	transaction_id UUID NOT NULL REFERENCES transactions(id),
	transaction_item_id UUID NOT NULL REFERENCES transaction_items(id),
	base_amount DECIMAL(10, 2) NOT NULL,
	commission_type VARCHAR(20) NOT NULL,
	commission_value DECIMAL(10, 2) NOT NULL,
	commission_amount DECIMAL(10, 2) NOT NULL,
	status VARCHAR(50) DEFAULT 'pending',
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ── Settings and CMS ────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS clinic_settings (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	clinic_name VARCHAR(255),
	address TEXT,
	phone VARCHAR(20),
	email VARCHAR(255),
	tax_rate DECIMAL(5, 2),
	tax_inclusive BOOLEAN,
	low_stock_alerts BOOLEAN,
	appointment_reminders BOOLEAN,
	expiry_warnings BOOLEAN,
	reminder_hours_before INTEGER,
	whatsapp_reminder_enabled BOOLEAN,
	email_reminder_enabled BOOLEAN,
	whatsapp_business_phone_id VARCHAR(255),
	logo_url TEXT,
	invoice_header_title VARCHAR(255),
	invoice_header_description TEXT,
	invoice_footer_text TEXT,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(organization_id)
);

CREATE TABLE IF NOT EXISTS cms_pages (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	page_id VARCHAR(100) NOT NULL,
	data JSONB NOT NULL DEFAULT '{}'::jsonb,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(page_id, organization_id)
);

-- ── Inventory and service consumables ─────────────────────────────────────

CREATE TABLE IF NOT EXISTS stock_movements (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	product_id UUID NOT NULL REFERENCES products(id),
	movement_type VARCHAR(20) NOT NULL,
	quantity INTEGER NOT NULL,
	reason VARCHAR(255),
	reference_id UUID,
	reference_type VARCHAR(50),
	notes TEXT,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS service_consumables (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	service_id UUID NOT NULL REFERENCES services(id),
	product_id UUID NOT NULL REFERENCES products(id),
	quantity_used DECIMAL(10, 3) NOT NULL DEFAULT 1,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	updated_by UUID REFERENCES users(id),
	deleted_at TIMESTAMP,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(service_id, product_id)
);
`

const createIndexes = `
CREATE INDEX IF NOT EXISTS idx_organizations_slug ON organizations(slug);
CREATE INDEX IF NOT EXISTS idx_organizations_active ON organizations(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_organization_members_user ON organization_members(user_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_org ON organization_members(org_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_active ON organization_members(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_user_permissions_user ON user_permissions(user_id);
CREATE INDEX IF NOT EXISTS idx_user_permissions_org ON user_permissions(org_id);

CREATE INDEX IF NOT EXISTS idx_service_categories_org ON service_categories(organization_id);
CREATE INDEX IF NOT EXISTS idx_service_categories_active ON service_categories(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_services_org ON services(organization_id);
CREATE INDEX IF NOT EXISTS idx_services_category ON services(category_id);
CREATE INDEX IF NOT EXISTS idx_services_active ON services(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_product_categories_org ON product_categories(organization_id);
CREATE INDEX IF NOT EXISTS idx_product_categories_active ON product_categories(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_org ON products(organization_id);
CREATE INDEX IF NOT EXISTS idx_products_active ON products(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_staff_org ON staff(organization_id);
CREATE INDEX IF NOT EXISTS idx_staff_user ON staff(user_id);
CREATE INDEX IF NOT EXISTS idx_staff_active ON staff(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_patients_org ON patients(organization_id);
CREATE INDEX IF NOT EXISTS idx_patients_code ON patients(patient_code);
CREATE INDEX IF NOT EXISTS idx_patients_active ON patients(is_active) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_appointments_org ON appointments(organization_id);
CREATE INDEX IF NOT EXISTS idx_appointments_scheduled ON appointments(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_appointments_active ON appointments(status) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_transactions_org ON transactions(organization_id);
CREATE INDEX IF NOT EXISTS idx_transactions_code ON transactions(transaction_code);
CREATE INDEX IF NOT EXISTS idx_transactions_active ON transactions(payment_status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_appointment ON transactions(appointment_id) WHERE appointment_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_transaction_items_tx ON transaction_items(transaction_id);
CREATE INDEX IF NOT EXISTS idx_transaction_items_org ON transaction_items(organization_id);

CREATE INDEX IF NOT EXISTS idx_commissions_staff ON commissions(staff_id);
CREATE INDEX IF NOT EXISTS idx_commissions_org ON commissions(organization_id);
CREATE INDEX IF NOT EXISTS idx_commissions_active ON commissions(status) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_clinic_settings_org ON clinic_settings(organization_id);
CREATE INDEX IF NOT EXISTS idx_cms_pages_org ON cms_pages(organization_id);
CREATE INDEX IF NOT EXISTS idx_cms_pages_page_id ON cms_pages(page_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_product ON stock_movements(product_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_org ON stock_movements(organization_id);

CREATE INDEX IF NOT EXISTS idx_service_consumables_service ON service_consumables(service_id);
CREATE INDEX IF NOT EXISTS idx_service_consumables_org ON service_consumables(organization_id);
`

// addItemDiscountType adds discount_type column to transaction_items if it does not already exist.
const addItemDiscountType = `
ALTER TABLE transaction_items ADD COLUMN IF NOT EXISTS discount_type VARCHAR(50);
`

// addClinicSettingsMapsEmbed adds maps_embed_url column to clinic_settings for the Google Maps
// embed iframe src URL that is displayed on the landing page contact section.
const addClinicSettingsMapsEmbed = `
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS maps_embed_url TEXT;
`

// addClinicSettingsFavicon adds favicon_url column to clinic_settings so each
// organization can override the browser tab icon. logo_url already exists in
// the base schema but is included here for safety on legacy databases.
const addClinicSettingsFavicon = `
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS logo_url TEXT;
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS favicon_url TEXT;
`

// addConsumableFlag marks products as consumable items and tracks their usage category.
const addConsumableFlag = `
ALTER TABLE products ADD COLUMN IF NOT EXISTS is_consumable BOOLEAN DEFAULT false;
ALTER TABLE products ADD COLUMN IF NOT EXISTS consumable_category VARCHAR(100);
CREATE INDEX IF NOT EXISTS idx_products_consumable ON products(is_consumable) WHERE deleted_at IS NULL;
`

// addConsumableUsageLogs creates the consumable_usage_logs table which stores detailed
// records of when and why consumable products were used / dispensed.
const addConsumableUsageLogs = `
CREATE TABLE IF NOT EXISTS consumable_usage_logs (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	product_id UUID NOT NULL REFERENCES products(id),
	quantity DECIMAL(10,3) NOT NULL,
	usage_purpose VARCHAR(100) NOT NULL,
	reference_id UUID,
	reference_type VARCHAR(50),
	patient_name VARCHAR(255),
	service_name VARCHAR(255),
	notes TEXT,
	organization_id UUID REFERENCES organizations(id),
	created_by UUID REFERENCES users(id),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_consumable_usage_product ON consumable_usage_logs(product_id);
CREATE INDEX IF NOT EXISTS idx_consumable_usage_org ON consumable_usage_logs(organization_id);
CREATE INDEX IF NOT EXISTS idx_consumable_usage_purpose ON consumable_usage_logs(usage_purpose);
`

// addConsumablePermissions seeds the consumables:read and consumables:write permissions
// and assigns them to the appropriate roles.
const addConsumablePermissions = `
INSERT INTO permissions (id, resource, action, description) VALUES
	('consumables:read',  'consumables', 'read',  'View consumable products and usage history'),
	('consumables:write', 'consumables', 'write', 'Record consumable product usage')
ON CONFLICT (id) DO NOTHING;

INSERT INTO role_permissions (id, role, permission_id) VALUES
	(gen_random_uuid(), 'admin',     'consumables:read'),
	(gen_random_uuid(), 'admin',     'consumables:write'),
	(gen_random_uuid(), 'doctor',    'consumables:read'),
	(gen_random_uuid(), 'doctor',    'consumables:write'),
	(gen_random_uuid(), 'therapist', 'consumables:read'),
	(gen_random_uuid(), 'therapist', 'consumables:write'),
	(gen_random_uuid(), 'cashier',   'consumables:read')
ON CONFLICT (role, permission_id) DO NOTHING;
`

const backfillCommissionOrgID = `
-- Backfill commissions created before organization_id was set on insert
UPDATE commissions
SET organization_id = t.organization_id
FROM transactions t
WHERE commissions.transaction_id = t.id
  AND commissions.organization_id IS NULL;
`

const seedDefaultPermissions = `
INSERT INTO permissions (id, resource, action, description) VALUES
	('patients:read',       'patients',     'read',   'View patients'),
	('patients:write',      'patients',     'write',  'Create and edit patients'),
	('patients:delete',     'patients',     'delete', 'Delete patients'),
	('appointments:read',   'appointments', 'read',   'View appointments'),
	('appointments:write',  'appointments', 'write',  'Create and edit appointments'),
	('appointments:delete', 'appointments', 'delete', 'Delete appointments'),
	('services:read',       'services',     'read',   'View services'),
	('services:write',      'services',     'write',  'Create and edit services'),
	('services:delete',     'services',     'delete', 'Delete services'),
	('products:read',       'products',     'read',   'View products'),
	('products:write',      'products',     'write',  'Create and edit products'),
	('products:delete',     'products',     'delete', 'Delete products'),
	('categories:read',     'categories',   'read',   'View categories'),
	('categories:write',    'categories',   'write',  'Create and edit categories'),
	('categories:delete',   'categories',   'delete', 'Delete categories'),
	('transactions:read',   'transactions', 'read',   'View transactions'),
	('transactions:write',  'transactions', 'write',  'Create and process transactions'),
	('transactions:delete', 'transactions', 'delete', 'Delete transactions'),
	('commissions:read',    'commissions',  'read',   'View commissions'),
	('commissions:write',   'commissions',  'write',  'Update commission status'),
	('staff:read',          'staff',        'read',   'View staff'),
	('staff:write',         'staff',        'write',  'Create and edit staff'),
	('staff:delete',        'staff',        'delete', 'Delete staff'),
	('reports:read',        'reports',      'read',   'View reports and dashboard'),
	('settings:read',       'settings',     'read',   'View clinic settings'),
	('settings:write',      'settings',     'write',  'Update clinic settings'),
	('cms:read',            'cms',          'read',   'View CMS content'),
	('cms:write',           'cms',          'write',  'Edit CMS content'),
	('rbac:read',           'rbac',         'read',   'View RBAC settings'),
	('rbac:write',          'rbac',         'write',  'Manage roles and permissions'),
	('organization:read',   'organization', 'read',   'View organization info'),
	('organization:write',  'organization', 'write',  'Edit organization info'),
	('organization:delete', 'organization', 'delete', 'Delete organization')
ON CONFLICT (id) DO NOTHING;
`

const seedRolePermissions = `
INSERT INTO role_permissions (id, role, permission_id) VALUES
	-- admin: all permissions
	(gen_random_uuid(), 'admin', 'patients:read'),
	(gen_random_uuid(), 'admin', 'patients:write'),
	(gen_random_uuid(), 'admin', 'patients:delete'),
	(gen_random_uuid(), 'admin', 'appointments:read'),
	(gen_random_uuid(), 'admin', 'appointments:write'),
	(gen_random_uuid(), 'admin', 'appointments:delete'),
	(gen_random_uuid(), 'admin', 'services:read'),
	(gen_random_uuid(), 'admin', 'services:write'),
	(gen_random_uuid(), 'admin', 'services:delete'),
	(gen_random_uuid(), 'admin', 'products:read'),
	(gen_random_uuid(), 'admin', 'products:write'),
	(gen_random_uuid(), 'admin', 'products:delete'),
	(gen_random_uuid(), 'admin', 'categories:read'),
	(gen_random_uuid(), 'admin', 'categories:write'),
	(gen_random_uuid(), 'admin', 'categories:delete'),
	(gen_random_uuid(), 'admin', 'transactions:read'),
	(gen_random_uuid(), 'admin', 'transactions:write'),
	(gen_random_uuid(), 'admin', 'transactions:delete'),
	(gen_random_uuid(), 'admin', 'commissions:read'),
	(gen_random_uuid(), 'admin', 'commissions:write'),
	(gen_random_uuid(), 'admin', 'staff:read'),
	(gen_random_uuid(), 'admin', 'staff:write'),
	(gen_random_uuid(), 'admin', 'staff:delete'),
	(gen_random_uuid(), 'admin', 'reports:read'),
	(gen_random_uuid(), 'admin', 'settings:read'),
	(gen_random_uuid(), 'admin', 'settings:write'),
	(gen_random_uuid(), 'admin', 'cms:read'),
	(gen_random_uuid(), 'admin', 'cms:write'),
	(gen_random_uuid(), 'admin', 'rbac:read'),
	(gen_random_uuid(), 'admin', 'rbac:write'),
	(gen_random_uuid(), 'admin', 'organization:read'),
	(gen_random_uuid(), 'admin', 'organization:write'),
	(gen_random_uuid(), 'admin', 'organization:delete'),
	-- doctor
	(gen_random_uuid(), 'doctor', 'patients:read'),
	(gen_random_uuid(), 'doctor', 'patients:write'),
	(gen_random_uuid(), 'doctor', 'appointments:read'),
	(gen_random_uuid(), 'doctor', 'appointments:write'),
	(gen_random_uuid(), 'doctor', 'services:read'),
	(gen_random_uuid(), 'doctor', 'products:read'),
	(gen_random_uuid(), 'doctor', 'transactions:read'),
	(gen_random_uuid(), 'doctor', 'commissions:read'),
	(gen_random_uuid(), 'doctor', 'reports:read'),
	-- therapist
	(gen_random_uuid(), 'therapist', 'patients:read'),
	(gen_random_uuid(), 'therapist', 'appointments:read'),
	(gen_random_uuid(), 'therapist', 'services:read'),
	(gen_random_uuid(), 'therapist', 'products:read'),
	(gen_random_uuid(), 'therapist', 'transactions:read'),
	(gen_random_uuid(), 'therapist', 'commissions:read'),
	-- cashier
	(gen_random_uuid(), 'cashier', 'patients:read'),
	(gen_random_uuid(), 'cashier', 'patients:write'),
	(gen_random_uuid(), 'cashier', 'appointments:read'),
	(gen_random_uuid(), 'cashier', 'appointments:write'),
	(gen_random_uuid(), 'cashier', 'transactions:read'),
	(gen_random_uuid(), 'cashier', 'transactions:write'),
	(gen_random_uuid(), 'cashier', 'services:read'),
	(gen_random_uuid(), 'cashier', 'products:read'),
	(gen_random_uuid(), 'cashier', 'categories:read'),
	(gen_random_uuid(), 'cashier', 'reports:read')
ON CONFLICT (role, permission_id) DO NOTHING;
`

const addWhatsappTables = `
CREATE TABLE IF NOT EXISTS clinic_whatsapp_devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id),
    name VARCHAR(100) NOT NULL,
    jid VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(organization_id, jid)
);

CREATE TABLE IF NOT EXISTS whatsapp_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_whatsapp_templates_org ON whatsapp_templates(organization_id);
`

// addServiceConsumableGroups introduces the "alternative consumable" system.
//
// service_consumable_groups   — defines a consumable *requirement* for a service
//
//	(e.g. "Masker wajah, qty 1 per session")
//
// service_consumable_group_items — lists the alternative products that can fulfil
//
//	a requirement, in priority order (0 = most preferred).
//	When the transaction is paid the cashier selects one alternative; if its stock
//	is 0 the transaction is blocked.
//
// transaction_items gains selected_consumable_product_id so we know which exact
// product was consumed for a service item.
const addServiceConsumableGroups = `
CREATE TABLE IF NOT EXISTS service_consumable_groups (
    id              UUID PRIMARY KEY,
    service_id      UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    quantity_used   DECIMAL(10,3) NOT NULL DEFAULT 1,
    organization_id UUID REFERENCES organizations(id),
    created_by      UUID REFERENCES users(id),
    updated_by      UUID REFERENCES users(id),
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_scg_service    ON service_consumable_groups(service_id);
CREATE INDEX IF NOT EXISTS idx_scg_org        ON service_consumable_groups(organization_id);
CREATE INDEX IF NOT EXISTS idx_scg_active     ON service_consumable_groups(service_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS service_consumable_group_items (
    id              UUID PRIMARY KEY,
    group_id        UUID NOT NULL REFERENCES service_consumable_groups(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id),
    priority        INT NOT NULL DEFAULT 0,
    organization_id UUID REFERENCES organizations(id),
    created_by      UUID REFERENCES users(id),
    deleted_at      TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (group_id, product_id)
);
CREATE INDEX IF NOT EXISTS idx_scgi_group     ON service_consumable_group_items(group_id);
CREATE INDEX IF NOT EXISTS idx_scgi_product   ON service_consumable_group_items(product_id);
CREATE INDEX IF NOT EXISTS idx_scgi_active    ON service_consumable_group_items(group_id) WHERE deleted_at IS NULL;

-- Track which specific consumable product was used for a service item
ALTER TABLE transaction_items
    ADD COLUMN IF NOT EXISTS selected_consumable_product_id UUID REFERENCES products(id);
`

const migrateCmsPagesTenantUnique = `
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'cms_pages'::regclass
          AND conname = 'cms_pages_page_id_key'
    ) THEN
        ALTER TABLE cms_pages DROP CONSTRAINT cms_pages_page_id_key;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'cms_pages'::regclass
          AND conname = 'cms_pages_page_id_organization_id_key'
    ) THEN
        ALTER TABLE cms_pages
            ADD CONSTRAINT cms_pages_page_id_organization_id_key
            UNIQUE (page_id, organization_id);
    END IF;
END $$;
`

const addOmnichannelTables = `
CREATE TABLE IF NOT EXISTS omni_conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    platform VARCHAR(50) NOT NULL,
    device_id VARCHAR(100),
    customer_identifier VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) DEFAULT '',
    last_message_content TEXT,
    last_message_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    unread_count INT DEFAULT 0,
    status VARCHAR(50) DEFAULT 'open',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(organization_id, platform, customer_identifier)
);
CREATE INDEX IF NOT EXISTS idx_omni_conversations_org ON omni_conversations(organization_id);

CREATE TABLE IF NOT EXISTS omni_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES omni_conversations(id) ON DELETE CASCADE,
    direction VARCHAR(20) NOT NULL,
    status VARCHAR(50) DEFAULT 'sent',
    content_type VARCHAR(50) DEFAULT 'text',
    content TEXT,
    media_url TEXT,
    sender_user_id UUID REFERENCES users(id),
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_omni_messages_conv ON omni_messages(conversation_id);
`
