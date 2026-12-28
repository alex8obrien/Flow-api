package server

import (
	"net/http"
	"strings"
	"uuid"

	"github.com/alex8obrien/flow/internal/auth"
	"github.com/alex8obrien/flow/internal/repository"

	"github.com/labstack/echo/v5"
)

const UserIDContextKey = "user.id"

type AuthMiddleware struct {
	db repository.LinkRepository
	v  auth.Verifier
}

func NewAuthMiddleware(db repository.LinkRepository, v auth.Verifier) *AuthMiddleware {
	return &AuthMiddleware{
		db: db,
		v:  v,
	}
}

func (m AuthMiddleware) Middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		// Extract the token from the header
		header := c.Request().Header.Get(echo.HeaderAuthorization)
		if !strings.HasPrefix(header, "Bearer ") {
			return echo.NewHTTPError(http.StatusUnauthorized, "missing bearer token")
		}

		// Verify token against the JWK
		claims, err := m.v.Verify(
			c.Request().Context(),
			strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")),
		)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid access token")
		}

		// Check that the user exists in the database
		userID, err := m.db.UserExists(c.Request().Context(), claims.Subject)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if userID == uuid.Nil() {
			return echo.NewHTTPError(http.StatusUnauthorized, "user not found")
		}

		c.Set(UserIDContextKey, userID)
		return next(c)
	}
}
