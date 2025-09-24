package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizkyharahap/swimo-api/config"
	"github.com/rizkyharahap/swimo-api/internal/middleware"
)

func Register(app *fiber.App, cfg *config.Config, h *TrainingHandler) {
	apiV1 := app.Group("/api/v1/training")
	apiV1.Use(middleware.AuthMiddleware(cfg.Auth.JWTSecret))

	apiV1.Get("/", h.GetList)
	apiV1.Get("/last", h.GetLastTraining)
	apiV1.Get("/:id", h.GetByID)
}
