package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse is the unified envelope for all JSON responses.
type APIResponse struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// Success builds a success response body.
func Success(data interface{}) APIResponse {
	return APIResponse{Code: 0, Data: data}
}

// Fail builds an error response body.
func Fail(code int, msg string) APIResponse {
	return APIResponse{Code: code, Message: msg}
}

// --- context-aware helpers ---

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Success(data))
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Success(data))
}

func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, Fail(http.StatusBadRequest, msg))
}

func Unauthorized(c *gin.Context, msg string) {
	c.JSON(http.StatusUnauthorized, Fail(http.StatusUnauthorized, msg))
}

func Forbidden(c *gin.Context, msg string) {
	c.JSON(http.StatusForbidden, Fail(http.StatusForbidden, msg))
}

func NotFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, Fail(http.StatusNotFound, msg))
}

func Conflict(c *gin.Context, msg string) {
	c.JSON(http.StatusConflict, Fail(http.StatusConflict, msg))
}

func InternalError(c *gin.Context, msg string) {
	c.JSON(http.StatusInternalServerError, Fail(http.StatusInternalServerError, msg))
}
