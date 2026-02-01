package store

import (
	"context"

	"gorm.io/gorm"
)

// Factory is the interface for creating store instances.
type Factory interface {
	Users() UserStore
	Files() FileStore
	Entities() EntityStore
	Transaction(ctx context.Context, fn func(txFactory Factory) error) error
}

// store is the concrete implementation of Factory.
type store struct {
	db *gorm.DB
}

// NewStore creates a new store factory.
func NewStore(db *gorm.DB) Factory {
	return &store{db: db}
}

// Users returns a UserStore instance.
func (s *store) Users() UserStore {
	return newUserStore(s.db)
}

// Files returns a FileStore instance.
func (s *store) Files() FileStore {
	return newFileStore(s.db)
}

// Entities returns an EntityStore instance.
func (s *store) Entities() EntityStore {
	return newEntityStore(s.db)
}

// Transaction executes a function within a database transaction.
func (s *store) Transaction(ctx context.Context, fn func(txFactory Factory) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&store{db: tx})
	})
}
