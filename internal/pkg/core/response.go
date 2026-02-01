package core

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/pkg/errno"
)

// Response represents the standard API response structure.
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Success sends a successful response with data.
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Created sends a 201 Created response with data.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Response{
		Code:    0,
		Message: "created",
		Data:    data,
	})
}

// NoContent sends a 204 No Content response.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error sends an error response based on Errno.
func Error(c *gin.Context, err error) {
	e := errno.Decode(err)
	c.JSON(e.HTTP, Response{
		Code:    e.Code,
		Message: e.Message,
	})
}

// ErrorWithAbort sends an error response and aborts the request chain.
func ErrorWithAbort(c *gin.Context, err error) {
	Error(c, err)
	c.Abort()
}
