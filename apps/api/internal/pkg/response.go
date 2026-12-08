package pkg

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorDetail matches the PRD Section 10 error envelope: { "error": { "code": "...", "message": "...", "details": ... } }
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type ErrorEnvelope struct {
	Error ErrorDetail `json:"error"`
}

func RespondError(c *gin.Context, status int, code, message string, details ...any) {
	var det any
	if len(details) > 0 {
		det = details[0]
	}
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: det,
		},
	})
}

func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func RespondCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}
