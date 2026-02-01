package http

import (
	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/biz/user"
	"github.com/hiidy/cloudra/internal/pkg/contextx"
	"github.com/hiidy/cloudra/internal/pkg/core"
)

// RegisterRequest represents the registration request body.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nick     string `json:"nick" binding:"required"`
}

// LoginRequest represents the login request body.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RefreshRequest represents the token refresh request body.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Register handles user registration.
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.Error(c, err)
		return
	}

	resp, err := h.biz.Users().Register(c.Request.Context(), &user.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
		Nick:     req.Nick,
	})
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Created(c, gin.H{
		"user":  resp.User,
		"token": resp.Token,
	})
}

// Login handles user authentication.
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.Error(c, err)
		return
	}

	resp, err := h.biz.Users().Login(c.Request.Context(), &user.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Success(c, gin.H{
		"user":  resp.User,
		"token": resp.Token,
	})
}

// Refresh handles token refresh.
func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.Error(c, err)
		return
	}

	tokenPair, err := h.biz.Users().RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Success(c, gin.H{
		"token": tokenPair,
	})
}

// Me returns the current user's information.
func (h *Handler) Me(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, nil)
		return
	}

	usr, err := h.biz.Users().GetByID(c.Request.Context(), userID)
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Success(c, gin.H{
		"user": usr,
	})
}

// Logout handles user logout.
func (h *Handler) Logout(c *gin.Context) {
	core.Success(c, gin.H{
		"message": "logged out successfully",
	})
}
