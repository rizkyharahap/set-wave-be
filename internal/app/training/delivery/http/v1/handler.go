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

	return c.Status(http.StatusOK).JSON(response.Success{Data: res})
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

func (h *TrainingHandler) GetList(c *fiber.Ctx) error {
	// Parse query parameters
	queries := c.Queries()
	req := dto.NewTrainingListRequestFromQuery(queries)

	// Validate request
	if validationErrors := req.Validate(); len(validationErrors) > 0 {
		return c.Status(http.StatusBadRequest).JSON(response.Error{
			Message: "Validation failed",
			Errors:  validationErrors,
		})
	}

	// Get training list
	trainingItems, totalPages, err := h.trainingUsecase.GetList(c.Context(), req)
	if err != nil {
		return err
	}

	// Check if no results found
	if len(trainingItems) == 0 {
		return c.Status(http.StatusNotFound).JSON(response.SuccessPagination{
			Data: []dto.TrainingItemResponse{},
			Pagination: response.Pagination{
				Page:       0,
				Limit:      req.GetLimit(),
				TotalPages: 0,
			},
		})
	}

	// Create response with pagination
	return c.Status(http.StatusOK).JSON(response.SuccessPagination{
		Data: trainingItems,
		Pagination: response.Pagination{
			Page:       req.GetPage(),
			Limit:      req.GetLimit(),
			TotalPages: totalPages,
		},
	})
}
