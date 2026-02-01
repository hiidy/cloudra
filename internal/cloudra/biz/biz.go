package biz

import (
	"github.com/hiidy/cloudra/internal/cloudra/biz/file"
	"github.com/hiidy/cloudra/internal/cloudra/biz/user"
	"github.com/hiidy/cloudra/internal/cloudra/store"
	"github.com/hiidy/cloudra/pkg/auth"
	"github.com/hiidy/cloudra/storage"
)

// Biz is the interface for accessing business logic services.
type Biz interface {
	Users() user.UserBiz
	Files() file.FileBiz
}

type biz struct {
	store   store.Factory
	auth    auth.Manager
	storage storage.Driver
}

// NewBiz creates a new business logic layer.
func NewBiz(store store.Factory, auth auth.Manager, storage storage.Driver) Biz {
	return &biz{
		store:   store,
		auth:    auth,
		storage: storage,
	}
}

// Users returns the user business logic service.
func (b *biz) Users() user.UserBiz {
	return user.NewUserBiz(b.store, b.auth)
}

// Files returns the file business logic service.
func (b *biz) Files() file.FileBiz {
	return file.NewFileBiz(b.store, b.storage)
}
