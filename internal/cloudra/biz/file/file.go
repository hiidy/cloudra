package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/hiidy/cloudra/internal/cloudra/model"
	"github.com/hiidy/cloudra/internal/cloudra/pkg/errno"
	"github.com/hiidy/cloudra/internal/cloudra/store"
	"github.com/hiidy/cloudra/pkg/util"
	"github.com/hiidy/cloudra/storage"
	"gorm.io/gorm"
)

// FileBiz defines the file business logic interface.
type FileBiz interface {
	Upload(ctx context.Context, userID uint, req *UploadRequest) (*model.File, error)
	Download(ctx context.Context, userID uint, fileID uint) (*DownloadResponse, error)
	List(ctx context.Context, userID uint, parentID *uint) ([]model.File, error)
	Delete(ctx context.Context, userID uint, fileID uint) error
	CreateFolder(ctx context.Context, userID uint, req *CreateFolderRequest) (*model.File, error)
}

// UploadRequest represents a file upload request.
type UploadRequest struct {
	Filename string
	Content  []byte
	ParentID *uint
}

// DownloadResponse contains file download information.
type DownloadResponse struct {
	File   *model.File
	Reader io.ReadCloser
}

// CreateFolderRequest represents a folder creation request.
type CreateFolderRequest struct {
	Name     string
	ParentID *uint
}

type fileBiz struct {
	store   store.Factory
	storage storage.Driver
}

// NewFileBiz creates a new file business logic instance.
func NewFileBiz(store store.Factory, storage storage.Driver) FileBiz {
	return &fileBiz{
		store:   store,
		storage: storage,
	}
}

// Upload uploads a file for a user.
func (b *fileBiz) Upload(ctx context.Context, userID uint, req *UploadRequest) (*model.File, error) {
	if req.ParentID != nil {
		parent, err := b.store.Files().GetByIDAndOwner(ctx, *req.ParentID, userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errno.ErrParentNotFound
			}
			return nil, errno.ErrDatabase.Wrap(err)
		}
		if !parent.IsFolder() {
			return nil, errno.ErrInvalidParent
		}
	}

	// Calculate content hash
	hasher := sha256.New()
	hasher.Write(req.Content)
	hash := hex.EncodeToString(hasher.Sum(nil))
	size := uint64(len(req.Content))

	// Check for existing entity with same hash
	var entity *model.Entity
	existingEntity, err := b.store.Entities().GetByHash(ctx, hash)
	if err == nil {
		entity = existingEntity
		if err := b.store.Entities().IncrementRef(ctx, entity); err != nil {
			return nil, errno.ErrDatabase.Wrap(err)
		}
	} else {
		// Create new entity
		randomName, err := util.RandomHex(16)
		if err != nil {
			return nil, errno.ErrInternal.Wrap(err)
		}
		storagePath := fmt.Sprintf("%s/%s", randomName[:2], randomName)

		if err := b.storage.Put(storagePath, newByteReader(req.Content), int64(size)); err != nil {
			return nil, errno.ErrFileSaveFailed.Wrap(err)
		}

		entity = &model.Entity{
			Source:         storagePath,
			Size:           size,
			Hash:           hash,
			ReferenceCount: 1,
		}
		if err := b.store.Entities().Create(ctx, entity); err != nil {
			return nil, errno.ErrDatabase.Wrap(err)
		}
	}

	// Create file record
	file := &model.File{
		Type:     model.FileTypeFile,
		Name:     req.Filename,
		OwnerID:  userID,
		Size:     size,
		ParentID: req.ParentID,
		EntityID: &entity.ID,
	}

	if err := b.store.Files().Create(ctx, file); err != nil {
		return nil, errno.ErrFileCreateFailed.Wrap(err)
	}

	// Update user storage
	user, err := b.store.Users().Get(ctx, userID)
	if err == nil {
		_ = b.store.Users().UpdateStorage(ctx, user, int64(size))
	}

	return file, nil
}

// Download retrieves a file for download.
func (b *fileBiz) Download(ctx context.Context, userID uint, fileID uint) (*DownloadResponse, error) {
	file, err := b.store.Files().GetByIDAndOwner(ctx, fileID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrFileNotFound
		}
		return nil, errno.ErrDatabase.Wrap(err)
	}

	if file.IsFolder() {
		return nil, errno.ErrCannotDownload
	}

	if file.EntityID == nil {
		return nil, errno.ErrEntityNotFound
	}

	entity, err := b.store.Entities().Get(ctx, *file.EntityID)
	if err != nil {
		return nil, errno.ErrEntityNotFound.Wrap(err)
	}

	reader, err := b.storage.Get(entity.Source)
	if err != nil {
		return nil, errno.ErrFileReadFailed.Wrap(err)
	}

	return &DownloadResponse{
		File:   file,
		Reader: reader,
	}, nil
}

// List returns files in a folder.
func (b *fileBiz) List(ctx context.Context, userID uint, parentID *uint) ([]model.File, error) {
	files, err := b.store.Files().GetByParent(ctx, userID, parentID)
	if err != nil {
		return nil, errno.ErrFileListFailed.Wrap(err)
	}
	return files, nil
}

// Delete removes a file or empty folder.
func (b *fileBiz) Delete(ctx context.Context, userID uint, fileID uint) error {
	file, err := b.store.Files().GetByIDAndOwner(ctx, fileID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errno.ErrFileNotFound
		}
		return errno.ErrDatabase.Wrap(err)
	}

	// Check if folder is empty
	if file.IsFolder() {
		children, err := b.store.Files().GetByParent(ctx, userID, &file.ID)
		if err != nil {
			return errno.ErrDatabase.Wrap(err)
		}
		if len(children) > 0 {
			return errno.ErrFolderNotEmpty
		}
	}

	// Handle entity reference count and storage cleanup
	if file.EntityID != nil {
		entity, err := b.store.Entities().Get(ctx, *file.EntityID)
		if err == nil {
			deleted, err := b.store.Entities().DecrementRef(ctx, entity)
			if err == nil && deleted {
				_ = b.storage.Delete(entity.Source)
			}
		}
	}

	// Delete file record
	if err := b.store.Files().Delete(ctx, file); err != nil {
		return errno.ErrFileDeleteFailed.Wrap(err)
	}

	// Update user storage
	if file.IsFile() {
		user, err := b.store.Users().Get(ctx, userID)
		if err == nil {
			_ = b.store.Users().UpdateStorage(ctx, user, -int64(file.Size))
		}
	}

	return nil
}

// CreateFolder creates a new folder.
func (b *fileBiz) CreateFolder(ctx context.Context, userID uint, req *CreateFolderRequest) (*model.File, error) {
	if req.ParentID != nil {
		parent, err := b.store.Files().GetByIDAndOwner(ctx, *req.ParentID, userID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errno.ErrParentNotFound
			}
			return nil, errno.ErrDatabase.Wrap(err)
		}
		if !parent.IsFolder() {
			return nil, errno.ErrInvalidParent
		}
	}

	folder := &model.File{
		Type:     model.FileTypeFolder,
		Name:     filepath.Base(req.Name),
		OwnerID:  userID,
		Size:     0,
		ParentID: req.ParentID,
	}

	if err := b.store.Files().Create(ctx, folder); err != nil {
		return nil, errno.ErrFileCreateFailed.Wrap(err)
	}

	return folder, nil
}

// byteReader is a simple io.Reader for byte slices.
type byteReader struct {
	data []byte
	pos  int
}

func newByteReader(data []byte) io.Reader {
	return &byteReader{data: data, pos: 0}
}

func (r *byteReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
