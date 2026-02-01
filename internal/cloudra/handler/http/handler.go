package http

import (
	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/biz"
	ginmw "github.com/hiidy/cloudra/internal/pkg/middleware/gin"
)

// Handler holds all HTTP handlers.
type Handler struct {
	biz biz.Biz
}

// NewHandler creates a new handler instance.
func NewHandler(biz biz.Biz) *Handler {
	return &Handler{biz: biz}
}

// RegisterRoutes registers all routes with the Gin engine.
func (h *Handler) RegisterRoutes(r *gin.Engine, authMiddleware ginmw.AuthMiddleware) {
	// Health check
	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")

	// User routes
	user := v1.Group("/user")
	{
		user.POST("/register", h.Register)
		user.POST("/login", h.Login)
		user.POST("/refresh", h.Refresh)

		userAuth := user.Group("")
		userAuth.Use(authMiddleware.Handle())
		{
			userAuth.GET("/me", h.Me)
			userAuth.POST("/logout", h.Logout)
		}
	}

	// File routes
	file := v1.Group("/file")
	file.Use(authMiddleware.Handle())
	{
		file.POST("/upload", h.Upload)
		file.GET("/download/:id", h.Download)
		file.GET("/list", h.List)
		file.DELETE("/:id", h.Delete)
		file.POST("/folder", h.CreateFolder)
	}
}

// Health handles health check requests.
func (h *Handler) Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"code":    0,
		"message": "success",
		"data":    gin.H{"status": "ok"},
	})
}
