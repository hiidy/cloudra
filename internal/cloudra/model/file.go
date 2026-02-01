package model

import (
	"time"

	"gorm.io/gorm"
)

// File type constants.
const (
	FileTypeFolder = 0
	FileTypeFile   = 1
)

// File represents a file or folder in the system.
type File struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Type      int            `json:"type"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	OwnerID   uint           `gorm:"not null;index" json:"owner_id"`
	Size      uint64         `gorm:"default:0" json:"size"`
	ParentID  *uint          `gorm:"index" json:"parent_id"`
	EntityID  *uint          `gorm:"index" json:"entity_id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for File.
func (File) TableName() string {
	return "files"
}

// IsFolder returns true if the file is a folder.
func (f *File) IsFolder() bool {
	return f.Type == FileTypeFolder
}

// IsFile returns true if the file is a regular file.
func (f *File) IsFile() bool {
	return f.Type == FileTypeFile
}

// Entity represents a physical file stored in the storage system.
type Entity struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Source         string         `gorm:"size:500;not null" json:"source"`
	Size           uint64         `gorm:"default:0" json:"size"`
	Hash           string         `gorm:"size:64;index" json:"hash"`
	ReferenceCount int            `gorm:"default:1" json:"reference_count"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for Entity.
func (Entity) TableName() string {
	return "entities"
}
