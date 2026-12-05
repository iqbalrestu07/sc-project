package promotion

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter, canWriteCMS gin.HandlerFunc) {
	handler := NewModule()

	router.GET("/promotions", handler.List)
	router.POST("/promotions", canWriteCMS, handler.Create)
	router.PUT("/promotions/:id", canWriteCMS, handler.Update)
	router.DELETE("/promotions/:id", canWriteCMS, handler.Delete)
}
