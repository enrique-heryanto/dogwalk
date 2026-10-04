package httpx

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"dogwalk/pkg/apperr"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// NoContent writes a bare 204 — there's no envelope, since a 204 has no body.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Error(c *gin.Context, err error) {
	appErr, ok := err.(*apperr.Error)
	if !ok {
		appErr = apperr.Internal("internal_error", "something went wrong", err)
	}

	status := appErr.HTTPStatus()
	if status >= http.StatusInternalServerError {
		if cause := appErr.Unwrap(); cause != nil {
			log.Printf("%s %s -> %d %s: %s: %v", c.Request.Method, c.Request.URL.Path, status, appErr.Code, appErr.Message, cause)
		} else {
			log.Printf("%s %s -> %d %s: %s", c.Request.Method, c.Request.URL.Path, status, appErr.Code, appErr.Message)
		}
	}

	c.JSON(status, gin.H{
		"error": errorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}
