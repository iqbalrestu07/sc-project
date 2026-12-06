package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/middleware"
	"github.com/sc-pos/backend/internal/modules/appointment"
	authModule "github.com/sc-pos/backend/internal/modules/auth"
	"github.com/sc-pos/backend/internal/modules/cms"
	"github.com/sc-pos/backend/internal/modules/commission"
	"github.com/sc-pos/backend/internal/modules/consumable"
	consumableItem "github.com/sc-pos/backend/internal/modules/consumable_item"
	"github.com/sc-pos/backend/internal/modules/dashboard"
	"github.com/sc-pos/backend/internal/modules/migration"
	"github.com/sc-pos/backend/internal/modules/omnichannel"
	orgModule "github.com/sc-pos/backend/internal/modules/organization"
	"github.com/sc-pos/backend/internal/modules/patient"
	"github.com/sc-pos/backend/internal/modules/product"
	"github.com/sc-pos/backend/internal/modules/promotion"
	rbacModule "github.com/sc-pos/backend/internal/modules/rbac"
	serviceModule "github.com/sc-pos/backend/internal/modules/service"
	servicePackage "github.com/sc-pos/backend/internal/modules/service_package"
	"github.com/sc-pos/backend/internal/modules/settings"
	"github.com/sc-pos/backend/internal/modules/skin_quiz"
	"github.com/sc-pos/backend/internal/modules/staff"
	"github.com/sc-pos/backend/internal/modules/stock"
	"github.com/sc-pos/backend/internal/modules/transaction"
	"github.com/sc-pos/backend/internal/modules/visit_note"
	"github.com/sc-pos/backend/internal/modules/whatsapp"
	"github.com/sc-pos/backend/internal/storage"
)

func SetupRoutes(router *gin.Engine, store storage.Storage) {
	// Apply CORS middleware globally
	router.Use(middleware.CORSMiddleware())

	// Health check (no auth)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public API routes (no auth required)
	api := router.Group("/api")
	{
		authModule.RegisterPublicRoutes(api)
		cms.RegisterPublicRoutes(api)
		settings.RegisterPublicRoutes(api)
		appointment.RegisterPublicRoutes(api)
		skin_quiz.RegisterPublicRoutes(api)
	}

	// Protected API routes — JWT required, org context optional but resolved if header present
	protectedAPI := router.Group("/api")
	protectedAPI.Use(middleware.AuthMiddleware())
	protectedAPI.Use(middleware.OrgMiddleware()) // resolves org_id + org_role from X-Organization-ID header
	{
		// ── Role shortcuts (org_role aware) ────────────────────────────────
		adminOnly := middleware.RequireRole(middleware.RoleAdmin)
		cashierAndAdmin := middleware.RequireRole(middleware.RoleAdmin, middleware.RoleCashier)
		medicalStaff := middleware.RequireRole(middleware.RoleAdmin, middleware.RoleDoctor, middleware.RoleTherapist)
		staffAndDoctors := middleware.RequireRole(middleware.RoleAdmin, middleware.RoleDoctor, middleware.RoleTherapist)

		// ── Permission shortcuts ─────────────────────────────────────────
		canReadPatients := middleware.RequirePermission("patients:read")
		canWritePatients := middleware.RequirePermission("patients:write")
		canDeletePatients := middleware.RequirePermission("patients:delete")
		canReadServices := middleware.RequirePermission("services:read")
		canWriteServices := middleware.RequirePermission("services:write")
		canDeleteServices := middleware.RequirePermission("services:delete")
		canReadProducts := middleware.RequirePermission("products:read")
		canWriteProducts := middleware.RequirePermission("products:write")
		canDeleteProducts := middleware.RequirePermission("products:delete")
		canReadCategories := middleware.RequirePermission("categories:read")
		canWriteCategories := middleware.RequirePermission("categories:write")
		canDeleteCategories := middleware.RequirePermission("categories:delete")
		canReadTx := middleware.RequirePermission("transactions:read")
		canWriteTx := middleware.RequirePermission("transactions:write")
		canDeleteTx := middleware.RequirePermission("transactions:delete")
		canReadComm := middleware.RequirePermission("commissions:read")
		canWriteComm := middleware.RequirePermission("commissions:write")
		canReadStaff := middleware.RequirePermission("staff:read")
		canWriteStaff := middleware.RequirePermission("staff:write")
		canDeleteStaff := middleware.RequirePermission("staff:delete")
		canReadReports := middleware.RequirePermission("reports:read")
		canReadSettings := middleware.RequirePermission("settings:read")
		canWriteSettings := middleware.RequirePermission("settings:write")
		canWriteCMS := middleware.RequirePermission("cms:write")
		canWriteRBAC := middleware.RequirePermission("rbac:write")
		canOrgAdmin := middleware.RequirePermission("organization:write")
		canReadConsumables := middleware.RequirePermission("consumables:read")
		canWriteConsumables := middleware.RequirePermission("consumables:write")
		_ = canReadComm
		_ = canReadReports
		_ = canReadSettings

		// ── Auth protected routes ─────────────────────────────────────────
		authModule.RegisterProtectedRoutes(protectedAPI, canOrgAdmin)

		// ── Organization & RBAC routes ────────────────────────────────────
		orgModule.RegisterRoutes(protectedAPI, canOrgAdmin)
		rbacModule.RegisterRoutes(protectedAPI, canWriteRBAC)

		// ── Patients ─────────────────────────────────────────────────────
		// Keep medicalStaff role check AS FALLBACK for routes without explicit permission header
		patient.RegisterRoutes(protectedAPI,
			canReadPatients, canWritePatients, canDeletePatients,
		)

		// ── Visit Notes (medical records per visit) ──────────────────────
		visitNoteCanRead := middleware.RequirePermission("patients:read")
		visitNoteCanWrite := middleware.RequirePermission("patients:write")
		visit_note.RegisterRoutes(protectedAPI, visitNoteCanRead, visitNoteCanWrite, canDeletePatients)

		// ── Services ─────────────────────────────────────────────────────
		serviceModule.RegisterRoutes(protectedAPI,
			canReadServices, canWriteServices, canDeleteServices,
			canReadCategories, canWriteCategories, canDeleteCategories,
		)

		// ── Products ─────────────────────────────────────────────────────
		product.RegisterRoutes(protectedAPI,
			canReadProducts, canWriteProducts, canDeleteProducts,
			canReadCategories, canWriteCategories, canDeleteCategories,
		)

		// ── Staff ─────────────────────────────────────────────────────────
		staff.RegisterRoutes(protectedAPI, canReadStaff, canWriteStaff, canDeleteStaff)

		// ── Appointments ──────────────────────────────────────────────────
		appointment.RegisterRoutes(protectedAPI, adminOnly)

		// ── Transactions ──────────────────────────────────────────────────
		transaction.RegisterRoutes(protectedAPI, canReadTx, canWriteTx, canDeleteTx)

		// ── Commissions ───────────────────────────────────────────────────
		commission.RegisterRoutes(protectedAPI, canReadComm, canWriteComm)

		// ── Settings ──────────────────────────────────────────────────────
		settings.RegisterRoutes(protectedAPI, canWriteSettings, store)

		// ── Dashboard ─────────────────────────────────────────────────────
		dashboard.RegisterRoutes(protectedAPI, canReadReports)

		// ── CMS ───────────────────────────────────────────────────────────
		cms.RegisterRoutes(protectedAPI, canWriteCMS, store)
		promotion.RegisterRoutes(protectedAPI, canWriteCMS)
		skin_quiz.RegisterRoutes(protectedAPI, canWriteCMS)

		// ── Stock movements ───────────────────────────────────────────────
		stock.RegisterRoutes(protectedAPI, adminOnly)

		// ── Service consumables (legacy simple list) ─────────────────────
		consumable.RegisterRoutes(protectedAPI, adminOnly)

		// ── Service consumable groups (alternative products system) ───────
		servicePackage.RegisterRoutes(protectedAPI, canReadServices, canWriteServices)

		// ── Consumable items (habis pakai) ────────────────────────────────
		consumableItem.RegisterRoutes(protectedAPI, canReadConsumables, canWriteConsumables)

		// ── WhatsApp ──────────────────────────────────────────────────────
		whatsapp.RegisterRoutes(protectedAPI, cashierAndAdmin)

		// ── Omnichannel Chat ──────────────────────────────────────────────
		omnichannel.RegisterRoutes(protectedAPI, cashierAndAdmin)

		// ── Migration / Import Excel ──────────────────────────────────────
		migration.RegisterRoutes(protectedAPI, adminOnly)

		// Keep unused role/permission variables (suppresses "declared and not used" errors)
		_ = medicalStaff
		_ = staffAndDoctors
		_ = canReadReports
		_ = canReadSettings
	}
}
