// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// UploadHandler handles file upload requests
type UploadHandler struct {
	storageService *service.StorageService
}

// NewUploadHandler creates a new UploadHandler instance
func NewUploadHandler(storageService *service.StorageService) *UploadHandler {
	return &UploadHandler{
		storageService: storageService,
	}
}

// UploadFileRequest represents the upload request
type UploadFileRequest struct {
	SubDir string `form:"subdir"` // Optional subdirectory (e.g., "patients", "lab-results")
}

// UploadFileResponse represents the upload response
type UploadFileResponse struct {
	ID           string `json:"id"`
	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mime_type"`
	Path         string `json:"path"`
	URL          string `json:"url"`
}

// UploadFile handles file upload
// @Summary Upload file
// @Description Upload a file (images, PDFs, documents) up to 10MB
// @Tags uploads
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "File to upload"
// @Param subdir formData string false "Subdirectory path (e.g., patients, lab-results)"
// @Success 201 {object} util.Response{data=UploadFileResponse}
// @Failure 400 {object} util.Response
// @Failure 413 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/uploads [post]
func (h *UploadHandler) UploadFile(c *gin.Context) {
	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		util.Error(c, http.StatusBadRequest, "File is required", "FILE_REQUIRED")
		return
	}

	// Get optional subdirectory
	subDir := c.DefaultPostForm("subdir", "")

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !h.storageService.ValidateFileType(ext) {
		util.Error(c, http.StatusBadRequest,
			"Invalid file type. Allowed types: jpg, jpeg, png, gif, pdf, doc, docx, xls, xlsx",
			"INVALID_FILE_TYPE")
		return
	}

	// Upload file
	fileInfo, err := h.storageService.UploadFile(c.Request.Context(), file, subDir)
	if err != nil {
		switch err {
		case service.ErrFileTooLarge:
			util.Error(c, http.StatusRequestEntityTooLarge,
				"File size exceeds maximum limit of 10MB", "FILE_TOO_LARGE")
		case service.ErrInvalidFileType:
			util.Error(c, http.StatusBadRequest, err.Error(), "INVALID_FILE_TYPE")
		default:
			util.Error(c, http.StatusInternalServerError,
				"Failed to upload file: "+err.Error(), "UPLOAD_ERROR")
		}
		return
	}

	// Build response
	response := UploadFileResponse{
		ID:           fileInfo.ID,
		Filename:     fileInfo.Filename,
		OriginalName: fileInfo.Original,
		Size:         fileInfo.Size,
		MimeType:     fileInfo.MimeType,
		Path:         fileInfo.Path,
		URL:          "/api/v1/uploads/" + fileInfo.Path,
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    response,
		Message: "File uploaded successfully",
	})
}

// ServeFile handles serving uploaded files
// @Summary Get file
// @Description Serve an uploaded file
// @Tags uploads
// @Produce octet-stream
// @Security BearerAuth
// @Param filename path string true "File path (subdir/filename)"
// @Success 200 {file} binary
// @Failure 404 {object} util.Response
// @Router /api/v1/uploads/{filename} [get]
func (h *UploadHandler) ServeFile(c *gin.Context) {
	// Get filename from path - this captures the full path including subdirectories
	filename := c.Param("filename")

	// Sanitize to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." || strings.Contains(filename, "..") {
		util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		return
	}

	// Get file path
	filePath, err := h.storageService.GetFilePath(filename)
	if err != nil {
		switch err {
		case service.ErrFileNotFound:
			util.Error(c, http.StatusNotFound, "File not found", "FILE_NOT_FOUND")
		case service.ErrPathTraversal:
			util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		default:
			util.Error(c, http.StatusInternalServerError, "Failed to get file", "GET_FILE_ERROR")
		}
		return
	}

	// Serve file
	c.FileAttachment(filePath, filename)
}

// DeleteFile handles file deletion
// @Summary Delete file
// @Description Delete an uploaded file
// @Tags uploads
// @Produce json
// @Security BearerAuth
// @Param filename path string true "File path (subdir/filename)"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/uploads/{filename} [delete]
func (h *UploadHandler) DeleteFile(c *gin.Context) {
	filename := c.Param("filename")

	// Sanitize to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." {
		util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		return
	}

	// Delete file
	if err := h.storageService.DeleteFile(c.Request.Context(), filename); err != nil {
		switch err {
		case service.ErrFileNotFound:
			util.Error(c, http.StatusNotFound, "File not found", "FILE_NOT_FOUND")
		case service.ErrPathTraversal:
			util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		default:
			util.Error(c, http.StatusInternalServerError, "Failed to delete file", "DELETE_ERROR")
		}
		return
	}

	util.Success(c, gin.H{
		"message": "File deleted successfully",
	})
}

// FileInfo handles getting file information
// @Summary Get file info
// @Description Get information about an uploaded file
// @Tags uploads
// @Produce json
// @Security BearerAuth
// @Param filename path string true "File path (subdir/filename)"
// @Success 200 {object} util.Response{data=UploadFileResponse}
// @Failure 404 {object} util.Response
// @Router /api/v1/uploads/{filename}/info [get]
func (h *UploadHandler) FileInfo(c *gin.Context) {
	filename := c.Param("filename")

	// Sanitize to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." {
		util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		return
	}

	// Get file info
	fileInfo, err := h.storageService.FileInfoByPath(c.Request.Context(), filename)
	if err != nil {
		switch err {
		case service.ErrFileNotFound:
			util.Error(c, http.StatusNotFound, "File not found", "FILE_NOT_FOUND")
		case service.ErrPathTraversal:
			util.Error(c, http.StatusBadRequest, "Invalid file path", "INVALID_PATH")
		default:
			util.Error(c, http.StatusInternalServerError, "Failed to get file info", "GET_INFO_ERROR")
		}
		return
	}

	response := UploadFileResponse{
		ID:           fileInfo.ID,
		Filename:     fileInfo.Filename,
		OriginalName: fileInfo.Original,
		Size:         fileInfo.Size,
		MimeType:     fileInfo.MimeType,
		Path:         fileInfo.Path,
		URL:          "/api/v1/uploads/" + fileInfo.Path,
	}

	util.Success(c, response)
}
