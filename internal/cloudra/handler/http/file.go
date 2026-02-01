package http

import (
	"fmt"
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/cloudra/biz/file"
	"github.com/hiidy/cloudra/internal/cloudra/pkg/errno"
	"github.com/hiidy/cloudra/internal/pkg/contextx"
	"github.com/hiidy/cloudra/internal/pkg/core"
)

// CreateFolderRequest represents folder creation request body.
type CreateFolderRequest struct {
	Name     string `json:"name" binding:"required"`
	ParentID *uint  `json:"parent_id"`
}

// Upload handles file upload.
func (h *Handler) Upload(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, errno.ErrUnauthorized)
		return
	}

	uploadedFile, header, err := c.Request.FormFile("file")
	if err != nil {
		core.Error(c, errno.ErrFileRequired)
		return
	}
	defer uploadedFile.Close()

	var parentID *uint
	if parentIDStr := c.PostForm("parent_id"); parentIDStr != "" {
		id, err := strconv.ParseUint(parentIDStr, 10, 32)
		if err != nil {
			core.Error(c, errno.ErrBadRequest.WithMessage("invalid parent_id"))
			return
		}
		pid := uint(id)
		parentID = &pid
	}

	content, err := io.ReadAll(uploadedFile)
	if err != nil {
		core.Error(c, errno.ErrFileReadFailed)
		return
	}

	f, err := h.biz.Files().Upload(c.Request.Context(), userID, &file.UploadRequest{
		Filename: header.Filename,
		Content:  content,
		ParentID: parentID,
	})
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Created(c, gin.H{
		"file": f,
	})
}

// Download handles file download.
func (h *Handler) Download(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, errno.ErrUnauthorized)
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		core.Error(c, errno.ErrBadRequest.WithMessage("invalid file id"))
		return
	}

	resp, err := h.biz.Files().Download(c.Request.Context(), userID, uint(id))
	if err != nil {
		core.Error(c, err)
		return
	}
	defer resp.Reader.Close()

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", resp.File.Name))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", strconv.FormatUint(resp.File.Size, 10))

	io.Copy(c.Writer, resp.Reader)
}

// List returns files in a folder.
func (h *Handler) List(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, errno.ErrUnauthorized)
		return
	}

	var parentID *uint
	if parentIDStr := c.Query("parent_id"); parentIDStr != "" {
		id, err := strconv.ParseUint(parentIDStr, 10, 32)
		if err != nil {
			core.Error(c, errno.ErrBadRequest.WithMessage("invalid parent_id"))
			return
		}
		pid := uint(id)
		parentID = &pid
	}

	files, err := h.biz.Files().List(c.Request.Context(), userID, parentID)
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Success(c, gin.H{
		"files": files,
	})
}

// Delete removes a file or folder.
func (h *Handler) Delete(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, errno.ErrUnauthorized)
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		core.Error(c, errno.ErrBadRequest.WithMessage("invalid file id"))
		return
	}

	if err := h.biz.Files().Delete(c.Request.Context(), userID, uint(id)); err != nil {
		core.Error(c, err)
		return
	}

	core.Success(c, gin.H{
		"message": "file deleted successfully",
	})
}

// CreateFolder creates a new folder.
func (h *Handler) CreateFolder(c *gin.Context) {
	userID := contextx.UserID(c.Request.Context())
	if userID == 0 {
		core.Error(c, errno.ErrUnauthorized)
		return
	}

	var req CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.Error(c, err)
		return
	}

	folder, err := h.biz.Files().CreateFolder(c.Request.Context(), userID, &file.CreateFolderRequest{
		Name:     req.Name,
		ParentID: req.ParentID,
	})
	if err != nil {
		core.Error(c, err)
		return
	}

	core.Created(c, gin.H{
		"folder": folder,
	})
}
