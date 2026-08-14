package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RespondOK sends an HTTP 200 response with data
func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

// RespondCreated sends an HTTP 201 response with data
func RespondCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, data)
}

// RespondError sends a standardized error response
func RespondError(c *gin.Context, statusCode int, message string, details ...any) {
	resp := gin.H{"error": message}
	if len(details) > 0 && details[0] != nil {
		resp["details"] = details[0]
	}
	c.JSON(statusCode, resp)
}

// RespondBadRequest sends an HTTP 400 response
func RespondBadRequest(c *gin.Context, message string, details ...any) {
	RespondError(c, http.StatusBadRequest, message, details...)
}

// RespondUnauthorized sends an HTTP 401 response
func RespondUnauthorized(c *gin.Context, message string) {
	RespondError(c, http.StatusUnauthorized, message)
}

// RespondForbidden sends an HTTP 403 response
func RespondForbidden(c *gin.Context, message string) {
	RespondError(c, http.StatusForbidden, message)
}

// RespondNotFound sends an HTTP 404 response
func RespondNotFound(c *gin.Context, message string) {
	RespondError(c, http.StatusNotFound, message)
}

// RespondInternalError sends an HTTP 500 response
func RespondInternalError(c *gin.Context, message string, details ...any) {
	RespondError(c, http.StatusInternalServerError, message, details...)
}
