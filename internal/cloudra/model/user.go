package model

import (
	"time"

	"gorm.io/gorm"
)

// User status constants.
const (
	UserStatusActive   = 0
	UserStatusInactive = 1
	UserStatusBanned   = 2
)

// User represents a user in the system.
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Email     string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Nick      string         `gorm:"size:100;not null" json:"nick"`
	Password  string         `gorm:"size:255;not null" json:"-"`
	Status    int            `gorm:"default:0" json:"status"`
	Storage   uint64         `gorm:"default:0" json:"storage"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for User.
func (User) TableName() string {
	return "users"
}

// IsActive returns true if the user status is active.
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}
