package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizkyharahap/swimo-api/config"
	"github.com/rizkyharahap/swimo-api/internal/middleware"
)

func Register(app *fiber.App, cfg *config.Config, h *TrainingHandler) {
	apiV1 := app.Group("/api/v1")

	// Public training routes
	apiV1.Get("/training/:id", h.GetByID)

	// Protected training routes (require authentication)
	trainingProtected := apiV1.Group("/training")
	trainingProtected.Use(middleware.AuthMiddleware(cfg.Auth.JWTSecret))
	trainingProtected.Get("/last", h.GetLastTraining)
}
