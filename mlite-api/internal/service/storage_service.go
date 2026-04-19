// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrFileTooLarge    = errors.New("file size exceeds maximum limit of 10MB")
	ErrInvalidFileType = errors.New("invalid file type")
	ErrFileNotFound    = errors.New("file not found")
	ErrPathTraversal   = errors.New("path traversal detected")
	ErrUploadFailed    = errors.New("failed to upload file")
	ErrDeleteFailed    = errors.New("failed to delete file")
)

// StorageService provides file storage operations
type StorageService struct {
	uploadDir    string
	maxFileSize  int64
	allowedTypes map[string]bool
}

// NewStorageService creates a new StorageService instance
func NewStorageService(uploadDir string) *StorageService {
	// Default allowed file types (safe types for medical records and images)
	allowedTypes := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".pdf":  true,
		".doc":  true,
		".docx": true,
		".xls":  true,
		".xlsx": true,
	}

	return &StorageService{
		uploadDir:    uploadDir,
		maxFileSize:  10 * 1024 * 1024, // 10MB
		allowedTypes: allowedTypes,
	}
}

// FileInfo contains information about an uploaded file
type FileInfo struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Original string `json:"original_name"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Path     string `json:"path"`
}

// UploadFile uploads a file to the storage
func (s *StorageService) UploadFile(ctx context.Context, file *multipart.FileHeader, subDir string) (*FileInfo, error) {
	// Validate file size
	if file.Size > s.maxFileSize {
		return nil, ErrFileTooLarge
	}

	// Validate file type
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !s.allowedTypes[ext] {
		return nil, fmt.Errorf("%w: extension %s is not allowed", ErrInvalidFileType, ext)
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Generate unique filename using UUID
	fileID := uuid.New().String()
	newFilename := fmt.Sprintf("%s%s", fileID, ext)

	// Create target directory
	targetDir := filepath.Join(s.uploadDir, subDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Create destination file
	dstPath := filepath.Join(targetDir, newFilename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(dstPath) // Clean up failed upload
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Detect MIME type
	mimeType := file.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	return &FileInfo{
		ID:       fileID,
		Filename: newFilename,
		Original: file.Filename,
		Size:     file.Size,
		MimeType: mimeType,
		Path:     filepath.Join(subDir, newFilename),
	}, nil
}

// GetFile retrieves a file from storage
func (s *StorageService) GetFile(ctx context.Context, filename string) (*os.File, error) {
	// Sanitize filename to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." {
		return nil, ErrPathTraversal
	}

	// Build file path
	filePath := filepath.Join(s.uploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, ErrFileNotFound
	}

	// Open file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, nil
}

// GetFilePath returns the full path to a file
func (s *StorageService) GetFilePath(filename string) (string, error) {
	// Sanitize filename to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." {
		return "", ErrPathTraversal
	}

	// Build file path
	filePath := filepath.Join(s.uploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", ErrFileNotFound
	}

	return filePath, nil
}

// DeleteFile deletes a file from storage
func (s *StorageService) DeleteFile(ctx context.Context, filename string) error {
	// Sanitize filename to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "." || filename == ".." {
		return ErrPathTraversal
	}

	// Build file path
	filePath := filepath.Join(s.uploadDir, filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return ErrFileNotFound
	}

	// Delete file
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// FileInfoByPath retrieves file information by path
func (s *StorageService) FileInfoByPath(ctx context.Context, relativePath string) (*FileInfo, error) {
	// Sanitize path to prevent path traversal
	relativePath = filepath.Clean("/" + relativePath)
	if strings.Contains(relativePath, "..") {
		return nil, ErrPathTraversal
	}

	// Build full path
	filePath := filepath.Join(s.uploadDir, relativePath)

	// Check if file exists
	stat, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return nil, ErrFileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	// Extract filename
	filename := filepath.Base(filePath)
	ext := filepath.Ext(filename)

	// Detect MIME type
	mimeType := s.detectMimeType(ext)

	return &FileInfo{
		ID:       strings.TrimSuffix(filename, ext),
		Filename: filename,
		Size:     stat.Size(),
		MimeType: mimeType,
		Path:     relativePath,
	}, nil
}

// ValidateFileType checks if a file extension is allowed
func (s *StorageService) ValidateFileType(ext string) bool {
	ext = strings.ToLower(ext)
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return s.allowedTypes[ext]
}

// detectMimeType returns the MIME type based on file extension
func (s *StorageService) detectMimeType(ext string) string {
	mimeTypes := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".pdf":  "application/pdf",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	}

	ext = strings.ToLower(ext)
	if mt, ok := mimeTypes[ext]; ok {
		return mt
	}
	return "application/octet-stream"
}

// Ensure main uploads directory exists
func (s *StorageService) EnsureUploadDir() error {
	return os.MkdirAll(s.uploadDir, 0755)
}
