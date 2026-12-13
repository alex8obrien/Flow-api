package server

import (
	"errors"
	"net/http"

	"github.com/alex8obrien/flow/internal/apperrors"

	"github.com/labstack/echo/v5"
)

func NewErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return // Response already returned
	}

	// Set default response
	code, msg := http.StatusInternalServerError, "internal server error"

	var appErr *apperrors.Error
	var httpErr *echo.HTTPError

	switch {
	// If handling an application error
	case errors.As(err, &appErr):
		code, msg = convertStatusCode(appErr.AppErr), appErr.Message

	// If handling an HTTP error
	case errors.As(err, &httpErr): // router 404/405, bind errors, etc.
		code, msg = httpErr.Code, http.StatusText(httpErr.Code)
	}

	// Log results
	if code >= http.StatusInternalServerError {
		c.Logger().ErrorContext(c.Request().Context(), "request failed", "err", err)
	} else {
		c.Logger().WarnContext(c.Request().Context(), "request rejected", "err", err)
	}

	// If HEAD request, return status code with no content
	if c.Request().Method == http.MethodHead {
		if responseErr := c.NoContent(code); responseErr != nil {
			c.Logger().ErrorContext(c.Request().Context(), "failed to return error response", "err", responseErr)
		}
		return
	}

	// Any other response type, return status code and JSON
	if responseErr := c.JSON(code, map[string]string{"error": msg}); responseErr != nil {
		c.Logger().ErrorContext(c.Request().Context(), "failed to return error response", "err", responseErr)
	}
}

func convertStatusCode(err apperrors.ApplicationError) int {
	switch err {
	case apperrors.ErrInternal:
		return http.StatusInternalServerError
	case apperrors.ErrInvalid:
		return http.StatusBadRequest
	case apperrors.ErrUnprocessable:
		return http.StatusUnprocessableEntity
	case apperrors.ErrUnauthorised:
		return http.StatusUnauthorized
	case apperrors.ErrForbidden:
		return http.StatusForbidden
	case apperrors.ErrNotFound:
		return http.StatusNotFound
	case apperrors.ErrConflict:
		return http.StatusConflict
	case apperrors.ErrUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
