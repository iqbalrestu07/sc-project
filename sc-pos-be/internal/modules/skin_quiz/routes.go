package skin_quiz

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/middleware"
)

func RegisterPublicRoutes(router gin.IRouter) {
	handler := NewModule()
	evalLimiter := middleware.RateLimit(30, time.Minute)

	router.GET("/public/skin-quiz/config", handler.GetPublicConfig)
	router.POST("/public/skin-quiz/evaluate", evalLimiter, handler.Evaluate)
}

func RegisterRoutes(router gin.IRouter, canWriteCMS gin.HandlerFunc) {
	handler := NewModule()

	router.GET("/skin-quiz/scenarios", handler.ListScenarios)
	router.POST("/skin-quiz/scenarios", canWriteCMS, handler.CreateScenario)
	router.POST("/skin-quiz/scenarios/generate-from-services", canWriteCMS, handler.GenerateScenarioFromServices)
	router.PUT("/skin-quiz/scenarios/:id", canWriteCMS, handler.UpdateScenario)
	router.PATCH("/skin-quiz/scenarios/:id/status", canWriteCMS, handler.SetScenarioActive)
	router.DELETE("/skin-quiz/scenarios/:id", canWriteCMS, handler.DeleteScenario)

	router.GET("/skin-quiz/questions", handler.ListQuestions)
	router.POST("/skin-quiz/questions", canWriteCMS, handler.CreateQuestion)
	router.PUT("/skin-quiz/questions/:id", canWriteCMS, handler.UpdateQuestion)
	router.DELETE("/skin-quiz/questions/:id", canWriteCMS, handler.DeleteQuestion)

	router.POST("/skin-quiz/options", canWriteCMS, handler.CreateOption)
	router.PUT("/skin-quiz/options/:id", canWriteCMS, handler.UpdateOption)
	router.DELETE("/skin-quiz/options/:id", canWriteCMS, handler.DeleteOption)

	router.GET("/skin-quiz/rules", handler.ListRules)
	router.POST("/skin-quiz/rules", canWriteCMS, handler.CreateRule)
	router.PUT("/skin-quiz/rules/:id", canWriteCMS, handler.UpdateRule)
	router.DELETE("/skin-quiz/rules/:id", canWriteCMS, handler.DeleteRule)

	router.GET("/skin-quiz/analytics", handler.GetAnalytics)
}
