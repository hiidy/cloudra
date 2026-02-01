package store

import (
	"context"
	"fmt"

	"github.com/hiidy/cloudra/internal/cloudra/model"
	"gorm.io/gorm"
)

// UserStore defines operations for user persistence.
type UserStore interface {
	Create(ctx context.Context, user *model.User) error
	Get(ctx context.Context, id uint) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	UpdateStorage(ctx context.Context, user *model.User, delta int64) error
}

type userStore struct {
	db *gorm.DB
}

func newUserStore(db *gorm.DB) UserStore {
	return &userStore{db: db}
}

// Create creates a new user.
func (s *userStore) Create(ctx context.Context, user *model.User) error {
	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// Get retrieves a user by ID.
func (s *userStore) Get(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("get user %d: %w", id, err)
	}
	return &user, nil
}

// GetByEmail retrieves a user by email.
func (s *userStore) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("get user by email %s: %w", email, err)
	}
	return &user, nil
}

// Update updates a user.
func (s *userStore) Update(ctx context.Context, user *model.User) error {
	if err := s.db.WithContext(ctx).Save(user).Error; err != nil {
		return fmt.Errorf("update user %d: %w", user.ID, err)
	}
	return nil
}

// UpdateStorage updates a user's storage usage.
func (s *userStore) UpdateStorage(ctx context.Context, user *model.User, delta int64) error {
	if delta < 0 && uint64(-delta) > user.Storage {
		user.Storage = 0
	} else {
		user.Storage = uint64(int64(user.Storage) + delta)
	}
	if err := s.db.WithContext(ctx).Model(user).Update("storage", user.Storage).Error; err != nil {
		return fmt.Errorf("update storage for user %d: %w", user.ID, err)
	}
	return nil
}
