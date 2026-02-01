package store

import (
	"context"
	"fmt"

	"github.com/hiidy/cloudra/internal/cloudra/model"
	"gorm.io/gorm"
)

// FileStore defines operations for file persistence.
type FileStore interface {
	Create(ctx context.Context, file *model.File) error
	Get(ctx context.Context, id uint) (*model.File, error)
	GetByIDAndOwner(ctx context.Context, id, ownerID uint) (*model.File, error)
	GetByParent(ctx context.Context, ownerID uint, parentID *uint) ([]model.File, error)
	Delete(ctx context.Context, file *model.File) error
}

type fileStore struct {
	db *gorm.DB
}

func newFileStore(db *gorm.DB) FileStore {
	return &fileStore{db: db}
}

// Create creates a new file record.
func (s *fileStore) Create(ctx context.Context, file *model.File) error {
	if err := s.db.WithContext(ctx).Create(file).Error; err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	return nil
}

// Get retrieves a file by ID.
func (s *fileStore) Get(ctx context.Context, id uint) (*model.File, error) {
	var file model.File
	if err := s.db.WithContext(ctx).First(&file, id).Error; err != nil {
		return nil, fmt.Errorf("get file %d: %w", id, err)
	}
	return &file, nil
}

// GetByIDAndOwner retrieves a file by ID and owner.
func (s *fileStore) GetByIDAndOwner(ctx context.Context, id, ownerID uint) (*model.File, error) {
	var file model.File
	err := s.db.WithContext(ctx).Where("id = ? AND owner_id = ?", id, ownerID).First(&file).Error
	if err != nil {
		return nil, fmt.Errorf("get file %d for owner %d: %w", id, ownerID, err)
	}
	return &file, nil
}

// GetByParent retrieves all files in a folder.
func (s *fileStore) GetByParent(ctx context.Context, ownerID uint, parentID *uint) ([]model.File, error) {
	var files []model.File
	query := s.db.WithContext(ctx).Where("owner_id = ?", ownerID)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	if err := query.Find(&files).Error; err != nil {
		return nil, fmt.Errorf("list files for owner %d in parent %v: %w", ownerID, parentID, err)
	}
	return files, nil
}

// Delete deletes a file record (soft delete).
func (s *fileStore) Delete(ctx context.Context, file *model.File) error {
	if err := s.db.WithContext(ctx).Delete(file).Error; err != nil {
		return fmt.Errorf("delete file %d: %w", file.ID, err)
	}
	return nil
}
