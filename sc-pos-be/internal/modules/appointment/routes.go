package appointment

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/middleware"
)

func RegisterPublicRoutes(router gin.IRouter) {
	handler := NewModule()
	bookingLimiter := middleware.RateLimit(15, time.Minute)

	router.GET("/public/landing-overview", handler.PublicLandingOverview)
	router.GET("/public/appointments/available-slots", handler.PublicAvailableSlots)
	router.POST("/public/appointments", bookingLimiter, handler.CreatePublicBooking)
}

func RegisterPublicRoutes(router gin.IRouter) {
	handler := NewModule()

	router.GET("/public/services", handler.PublicServices)
	router.POST("/public/appointments", handler.PublicCreate)
}

func RegisterRoutes(router gin.IRouter, admin gin.HandlerFunc) {
	handler := NewModule()

	router.GET("/appointments", handler.List)
	router.POST("/appointments", handler.Create)
	router.GET("/appointments/calendar", handler.Calendar)
	router.GET("/appointments/today", handler.TodayQueue)
	router.GET("/appointments/available-slots", handler.AvailableSlots)
	router.PATCH("/appointments/:id/status", handler.UpdateStatus)
	router.POST("/appointments/:id/cancel", handler.Cancel)
	router.GET("/appointments/:id", handler.Get)
	router.PUT("/appointments/:id", handler.Update)
	router.DELETE("/appointments/:id", admin, handler.Delete)
}
