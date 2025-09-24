package http

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/rizkyharahap/swimo-api/internal/app/training"
	"github.com/rizkyharahap/swimo-api/internal/app/training/dto"
	"github.com/rizkyharahap/swimo-api/pkg/response"
)

type TrainingHandler struct {
	trainingUsecase training.TrainingUsecase
}

func NewTrainingHandler(trainingUsecase training.TrainingUsecase) *TrainingHandler {
	return &TrainingHandler{trainingUsecase}
}

func (h *TrainingHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")

	res, err := h.trainingUsecase.GetById(c.Context(), id)
	if err != nil {
		if errors.Is(err, training.ErrTrainingNotFound) {
			return c.Status(http.StatusNotFound).JSON(response.Error{Message: "Training not found"})
		}
		return err
	}

	return c.Status(http.StatusCreated).JSON(response.Success{Data: res})
}

func (h *TrainingHandler) GetLastTraining(c *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(response.Error{Message: "Authentication required."})
	}

	session, err := h.trainingUsecase.GetLastTraining(c.Context(), userID)
	if err != nil {
		if errors.Is(err, training.ErrTrainingSessionNotFound) {
			return c.Status(http.StatusNotFound).JSON(response.Error{Message: "No training sessions found."})
		}
		return err
	}

	// Map to DTO response
	lastTrainingResponse := dto.LastTrainingResponse{
		Distance: session.Distance,
		Time:     session.Time,
		Pace:     session.Pace,
	}

	return c.Status(http.StatusOK).JSON(response.Success{Data: lastTrainingResponse})
}
