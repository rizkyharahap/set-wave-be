package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rizkyharahap/swimo-api/pkg/security"
)

var (
	ErrInvalidToken      = errors.New("invalid token")
	ErrMissingAuthHeader = errors.New("missing authorization header")
)

func AuthMiddleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "Authentication required.",
			})
		}

		// Check Bearer token format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid authorization header format",
			})
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := security.ParseToken(tokenString, []byte(secret))
		if err != nil {
			if errors.Is(err, security.ErrExpiredToken) {
				return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
					"message": "Token expired",
				})
			}
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid token",
			})
		}

		// Extract claims
		claims, ok := token.Claims.(*security.Claims)
		if !ok || !token.Valid {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "Invalid token claims",
			})
		}

		// Store user ID in context for use in handlers
		c.Locals("userID", claims.Sub)
		c.Locals("sessionID", claims.SessionID)
		c.Locals("userKind", claims.Kind)

		return c.Next()
	}
}
