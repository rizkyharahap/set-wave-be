package v1

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/rizkyharahap/swimo-api/internal/app/auth"
	"github.com/rizkyharahap/swimo-api/internal/app/auth/dto"
	"github.com/rizkyharahap/swimo-api/internal/app/auth/entity"
	"github.com/rizkyharahap/swimo-api/pkg/response"
)

type AuthHandler struct {
	authUsecase auth.AuthUsecase
}

func NewAuthHandler(authUsecase auth.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUsecase}
}

// Error represents an API error response.
// @Description The error model with a message and a map of validation errors.
// @Accept json
// @Produce json
type Error struct {
	// The error message.
	// @Example "Invalid JSON body."
	Message string `json:"message"`
	// A map of validation errors.
	// @Example {}
	Errors map[string]interface{} `json:"errors,omitempty"`
}

// CreateUser godoc
// @Summary Create a new user
// @Description Creates a new user with the provided data.
// @Tags users
// @Accept json
// @Produce json
// @Failure 400 {object} Error "Invalid request payload"
//
//	@Example {
//	  "message": "The request body is not a valid JSON.",
//	  "errors": {}
//	}
//
// @Router /users [post]
func (h *AuthHandler) SignUp(c *fiber.Ctx) error {
	var req dto.SignUpRequest
	if err := c.BodyParser(&req); err != nil {
		slog.Warn("signup parse error", slog.String("err", err.Error()))
		return c.Status(http.StatusBadRequest).JSON(response.Error{Message: "Invalid JSON body."})
	}

	if err := req.Validate(); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(
			response.Error{Message: "Validation Error", Errors: err},
		)
	}

	err := h.authUsecase.SignUp(c.Context(), req)
	if err != nil {
		if errors.Is(err, auth.ErrAccountExists) {
			return c.Status(http.StatusConflict).JSON(response.Error{Message: "Email already exists."})
		}
		return err
	}

	return c.Status(http.StatusCreated).JSON(response.Success{Message: "User registered successfully."})
}

func (h *AuthHandler) SignIn(c *fiber.Ctx) error {
	var req dto.SignInRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(response.Error{Message: "Invalid JSON body."})
	}

	if err := req.Validate(); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(
			response.Error{Message: "Validation Error", Errors: err},
		)
	}

	userAgent := string(c.Request().Header.UserAgent())

	out, err := h.authUsecase.SignIn(c.Context(), req, &userAgent)
	if err != nil {
		switch {
		case errors.Is(err, entity.ErrInvalidCreds):
			return c.Status(http.StatusUnauthorized).JSON(response.Error{Message: "Invalid Email or Passwords."})
		case errors.Is(err, auth.ErrLocked):
			return c.Status(http.StatusForbidden).JSON(response.Error{Message: "Your account has been locked."})
		default:
			return err
		}
	}

	return c.Status(http.StatusOK).JSON(response.Success{
		Data:    out,
		Message: "Sign-in successful.",
	})
}

func (h AuthHandler) SignInGuest(c *fiber.Ctx) error {
	userAgent := string(c.Request().Header.UserAgent())

	out, err := h.authUsecase.SignInGuest(c.Context(), &userAgent)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrGuestDisabled):
			return c.Status(http.StatusForbidden).JSON(response.Error{Message: "Guest sign-in is currently disabled. Please create an account."})
		case errors.Is(err, auth.ErrGuestLimited):
			return c.Status(http.StatusTooManyRequests).JSON(response.Error{Message: "Guest session limit reached. Please try again later."})
		default:
			return err
		}
	}

	return c.Status(http.StatusOK).JSON(response.Success{
		Data:    out,
		Message: "Guest sign-in successful.",
	})
}
