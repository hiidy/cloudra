package gin

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/pkg/errno"
	"github.com/hiidy/cloudra/internal/cloudra/store"
	"github.com/hiidy/cloudra/internal/pkg/contextx"
	"github.com/hiidy/cloudra/internal/pkg/core"
	"github.com/hiidy/cloudra/pkg/auth"
)

// AuthMiddleware defines the authentication middleware interface.
type AuthMiddleware interface {
	Handle() gin.HandlerFunc
}

type authMiddleware struct {
	store store.Factory
	auth  auth.Manager
}

// NewAuthMiddleware creates a new auth middleware.
func NewAuthMiddleware(store store.Factory, auth auth.Manager) AuthMiddleware {
	return &authMiddleware{
		store: store,
		auth:  auth,
	}
}

// Handle returns the gin middleware handler.
func (m *authMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			core.ErrorWithAbort(c, errno.ErrMissingAuthHeader)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			core.ErrorWithAbort(c, errno.ErrInvalidAuthFormat)
			return
		}

		tokenString := parts[1]
		claims, err := m.auth.ParseToken(tokenString)
		if err != nil {
			core.ErrorWithAbort(c, errno.ErrInvalidToken)
			return
		}

		if claims.TokenType != auth.AccessToken {
			core.ErrorWithAbort(c, errno.ErrInvalidTokenType)
			return
		}

		user, err := m.store.Users().Get(c.Request.Context(), claims.UserID)
		if err != nil {
			core.ErrorWithAbort(c, errno.ErrUserNotFound)
			return
		}

		if !user.IsActive() {
			core.ErrorWithAbort(c, errno.ErrAccountNotActive)
			return
		}

		if !m.auth.ValidateStateHash(claims, user.Password) {
			core.ErrorWithAbort(c, errno.ErrTokenInvalidated)
			return
		}

		// Set user info in context
		ctx := c.Request.Context()
		ctx = contextx.WithUserID(ctx, user.ID)
		ctx = contextx.WithUsername(ctx, user.Email)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
