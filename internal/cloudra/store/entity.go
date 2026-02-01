package store

import (
	"context"
	"fmt"

	"github.com/hiidy/cloudra/internal/cloudra/model"
	"gorm.io/gorm"
)

// EntityStore defines operations for entity persistence.
type EntityStore interface {
	Create(ctx context.Context, entity *model.Entity) error
	Get(ctx context.Context, id uint) (*model.Entity, error)
	GetByHash(ctx context.Context, hash string) (*model.Entity, error)
	IncrementRef(ctx context.Context, entity *model.Entity) error
	DecrementRef(ctx context.Context, entity *model.Entity) (deleted bool, err error)
	Delete(ctx context.Context, entity *model.Entity) error
}

type entityStore struct {
	db *gorm.DB
}

func newEntityStore(db *gorm.DB) EntityStore {
	return &entityStore{db: db}
}

// Create creates a new entity record.
func (s *entityStore) Create(ctx context.Context, entity *model.Entity) error {
	if err := s.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("create entity: %w", err)
	}
	return nil
}

// Get retrieves an entity by ID.
func (s *entityStore) Get(ctx context.Context, id uint) (*model.Entity, error) {
	var entity model.Entity
	if err := s.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return nil, fmt.Errorf("get entity %d: %w", id, err)
	}
	return &entity, nil
}

// GetByHash retrieves an entity by content hash.
func (s *entityStore) GetByHash(ctx context.Context, hash string) (*model.Entity, error) {
	var entity model.Entity
	if err := s.db.WithContext(ctx).Where("hash = ?", hash).First(&entity).Error; err != nil {
		return nil, fmt.Errorf("get entity by hash %s: %w", hash, err)
	}
	return &entity, nil
}

// IncrementRef increments the reference count of an entity.
func (s *entityStore) IncrementRef(ctx context.Context, entity *model.Entity) error {
	entity.ReferenceCount++
	if err := s.db.WithContext(ctx).Model(entity).Update("reference_count", entity.ReferenceCount).Error; err != nil {
		return fmt.Errorf("increment ref for entity %d: %w", entity.ID, err)
	}
	return nil
}

// DecrementRef decrements the reference count and deletes if zero.
// Returns true if the entity was deleted.
func (s *entityStore) DecrementRef(ctx context.Context, entity *model.Entity) (bool, error) {
	entity.ReferenceCount--
	if entity.ReferenceCount <= 0 {
		if err := s.db.WithContext(ctx).Delete(entity).Error; err != nil {
			return false, fmt.Errorf("delete entity %d: %w", entity.ID, err)
		}
		return true, nil
	}
	if err := s.db.WithContext(ctx).Model(entity).Update("reference_count", entity.ReferenceCount).Error; err != nil {
		return false, fmt.Errorf("decrement ref for entity %d: %w", entity.ID, err)
	}
	return false, nil
}

// Delete deletes an entity record.
func (s *entityStore) Delete(ctx context.Context, entity *model.Entity) error {
	if err := s.db.WithContext(ctx).Delete(entity).Error; err != nil {
		return fmt.Errorf("delete entity %d: %w", entity.ID, err)
	}
	return nil
}
