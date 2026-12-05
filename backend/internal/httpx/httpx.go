// Package httpx holds the JSON envelope, error type and request helpers shared by every handler.
package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Error is a client-facing error with a stable code and a bilingual message.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	En      string `json:"en"`
	Hi      string `json:"hi"`
	Details any    `json:"details,omitempty"`
}

func (e *Error) Error() string { return e.Code + ": " + e.En }

func NewError(status int, code, en, hi string) *Error {
	return &Error{Status: status, Code: code, En: en, Hi: hi}
}

var (
	ErrUnauthorized = NewError(http.StatusUnauthorized, "unauthorized", "Please log in again.", "कृपया फिर से लॉग इन करें।")
	ErrForbidden    = NewError(http.StatusForbidden, "forbidden", "You do not have permission for this action.", "आपको यह करने की अनुमति नहीं है।")
	ErrNotFound     = NewError(http.StatusNotFound, "not_found", "Not found.", "नहीं मिला।")
	ErrInternal     = NewError(http.StatusInternalServerError, "internal", "Something went wrong. Please try again.", "कुछ गलत हो गया। कृपया फिर से प्रयास करें।")
)

// OK writes {"data": ...}.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data, "meta": gin.H{"requestId": c.GetString("requestId")}})
}

// OKWithDisclaimer adds a bilingual disclaimer to meta, used by legal, scheme and detection endpoints.
func OKWithDisclaimer(c *gin.Context, status int, data any, en, hi string) {
	c.JSON(status, gin.H{"data": data, "meta": gin.H{
		"requestId":  c.GetString("requestId"),
		"disclaimer": gin.H{"en": en, "hi": hi},
	}})
}

// Fail writes an error. Unknown errors become a generic 500 so internals never leak.
func Fail(c *gin.Context, err error) {
	var e *Error
	if !errors.As(err, &e) {
		_ = c.Error(err) // logged by middleware
		e = ErrInternal
	}
	c.AbortWithStatusJSON(e.Status, gin.H{"error": e, "meta": gin.H{"requestId": c.GetString("requestId")}})
}

// BindJSON decodes and validates a JSON body, translating validator errors into field messages.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		Fail(c, validationError(err))
		return false
	}
	return true
}

// BindQuery decodes and validates query parameters.
func BindQuery(c *gin.Context, dst any) bool {
	if err := c.ShouldBindQuery(dst); err != nil {
		Fail(c, validationError(err))
		return false
	}
	return true
}

func validationError(err error) *Error {
	e := NewError(http.StatusUnprocessableEntity, "validation_failed", "Some fields are missing or invalid.", "कुछ जानकारी गलत है या छूट गई है।")
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		fields := map[string]string{}
		for _, fe := range ve {
			fields[lowerFirst(fe.Field())] = fe.Tag()
		}
		e.Details = fields
	} else {
		e.Details = "request body must be valid JSON"
	}
	return e
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Page reads ?page and ?limit with sane bounds.
func Page(c *gin.Context) (limit, offset int) {
	limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if page < 1 {
		page = 1
	}
	return limit, (page - 1) * limit
}

// UserID returns the authenticated user's ID ("" for guests).
func UserID(c *gin.Context) string { return c.GetString("userId") }

// Role returns the authenticated user's role ("" for guests).
func Role(c *gin.Context) string { return c.GetString("role") }
