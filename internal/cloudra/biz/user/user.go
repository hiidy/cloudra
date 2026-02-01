package user

import (
	"context"
	"errors"

	"github.com/hiidy/cloudra/internal/cloudra/model"
	"github.com/hiidy/cloudra/internal/cloudra/pkg/errno"
	"github.com/hiidy/cloudra/internal/cloudra/store"
	"github.com/hiidy/cloudra/pkg/auth"
	"gorm.io/gorm"
)

// UserBiz defines the user business logic interface.
type UserBiz interface {
	Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
	GetByID(ctx context.Context, userID uint) (*model.User, error)
	RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error)
}

// RegisterRequest represents a registration request.
type RegisterRequest struct {
	Email    string
	Password string
	Nick     string
}

// RegisterResponse represents a registration response.
type RegisterResponse struct {
	User  *model.User
	Token *auth.TokenPair
}

// LoginRequest represents a login request.
type LoginRequest struct {
	Email    string
	Password string
}

// LoginResponse represents a login response.
type LoginResponse struct {
	User  *model.User
	Token *auth.TokenPair
}

type userBiz struct {
	store store.Factory
	auth  auth.Manager
}

// NewUserBiz creates a new user business logic instance.
func NewUserBiz(store store.Factory, auth auth.Manager) UserBiz {
	return &userBiz{
		store: store,
		auth:  auth,
	}
}

// Register creates a new user account.
func (b *userBiz) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	if err := b.auth.ValidatePassword(req.Password); err != nil {
		return nil, errno.ErrWeakPassword.Wrap(err)
	}

	_, err := b.store.Users().GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, errno.ErrEmailExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errno.ErrDatabase.Wrap(err)
	}

	hashedPassword, err := b.auth.HashPassword(req.Password)
	if err != nil {
		return nil, errno.ErrPasswordHash.Wrap(err)
	}

	user := &model.User{
		Email:    req.Email,
		Nick:     req.Nick,
		Password: hashedPassword,
		Status:   model.UserStatusActive,
	}

	if err := b.store.Users().Create(ctx, user); err != nil {
		return nil, errno.ErrUserCreateFailed.Wrap(err)
	}

	tokenPair, err := b.auth.GenerateTokenPair(user.ID, user.Email, user.Password)
	if err != nil {
		return nil, errno.ErrTokenGeneration.Wrap(err)
	}

	return &RegisterResponse{
		User:  user,
		Token: tokenPair,
	}, nil
}

// Login authenticates a user and returns tokens.
func (b *userBiz) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	user, err := b.store.Users().GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrInvalidCredentials
		}
		return nil, errno.ErrDatabase.Wrap(err)
	}

	if !b.auth.VerifyPassword(req.Password, user.Password) {
		return nil, errno.ErrInvalidCredentials
	}

	if !user.IsActive() {
		return nil, errno.ErrAccountNotActive
	}

	// Migrate legacy SHA256 passwords to bcrypt on successful login
	if b.auth.NeedsMigration(user.Password) {
		newHash, err := b.auth.HashPassword(req.Password)
		if err == nil {
			user.Password = newHash
			_ = b.store.Users().Update(ctx, user)
		}
	}

	tokenPair, err := b.auth.GenerateTokenPair(user.ID, user.Email, user.Password)
	if err != nil {
		return nil, errno.ErrTokenGeneration.Wrap(err)
	}

	return &LoginResponse{
		User:  user,
		Token: tokenPair,
	}, nil
}

// GetByID retrieves a user by ID.
func (b *userBiz) GetByID(ctx context.Context, userID uint) (*model.User, error) {
	user, err := b.store.Users().Get(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrUserNotFound
		}
		return nil, errno.ErrDatabase.Wrap(err)
	}
	return user, nil
}

// RefreshToken generates new tokens from a refresh token.
func (b *userBiz) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	claims, err := b.auth.ParseToken(refreshToken)
	if err != nil {
		return nil, errno.ErrInvalidToken.Wrap(err)
	}

	if claims.TokenType != auth.RefreshToken {
		return nil, errno.ErrInvalidTokenType
	}

	user, err := b.store.Users().Get(ctx, claims.UserID)
	if err != nil {
		return nil, errno.ErrUserNotFound.Wrap(err)
	}

	if !b.auth.ValidateStateHash(claims, user.Password) {
		return nil, errno.ErrTokenInvalidated
	}

	tokenPair, err := b.auth.GenerateTokenPair(user.ID, user.Email, user.Password)
	if err != nil {
		return nil, errno.ErrTokenGeneration.Wrap(err)
	}

	return tokenPair, nil
}
