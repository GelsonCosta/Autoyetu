package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var safeIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`)

// FilesystemAdapter stores binary blobs directly on the server's local filesystem.
type FilesystemAdapter struct {
	baseDir string
}

// NewFilesystemAdapter creates a new local filesystem storage adapter.
func NewFilesystemAdapter(baseDir string) (*FilesystemAdapter, error) {
	if baseDir == "" {
		baseDir = "./data/blobs"
	}
	absPath, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("invalid storage base dir: %w", err)
	}

	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage base dir %s: %w", absPath, err)
	}

	return &FilesystemAdapter{baseDir: absPath}, nil
}

func (f *FilesystemAdapter) Name() string {
	return "filesystem"
}

// Write streams data from reader into a file on disk using a fixed 64KB buffer.
func (f *FilesystemAdapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	if executionID == "" {
		executionID = "global"
	}
	if fileID == "" {
		fileID = "file"
	}

	// Sanitize path components
	executionID = sanitizePathComponent(executionID)
	fileID = sanitizePathComponent(fileID)

	targetDir := filepath.Join(f.baseDir, executionID)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", 0, fmt.Errorf("failed to create execution blob dir: %w", err)
	}

	finalPath := filepath.Join(targetDir, fileID+".bin")
	tempPath := filepath.Join(targetDir, fileID+".tmp")

	outFile, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create temp blob file: %w", err)
	}

	// 64KB buffer to ensure low constant RAM usage during huge file transfers
	buf := make([]byte, 64*1024)
	n, err := io.CopyBuffer(outFile, reader, buf)
	closeErr := outFile.Close()

	if err != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("error streaming blob to disk: %w", err)
	}
	if closeErr != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("error closing blob file: %w", closeErr)
	}

	// Atomic rename to final file
	if err := os.Rename(tempPath, finalPath); err != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("failed to finalize blob file: %w", err)
	}

	relPath, err := filepath.Rel(f.baseDir, finalPath)
	if err != nil {
		relPath = filepath.Join(executionID, fileID+".bin")
	}

	return filepath.ToSlash(relPath), n, nil
}

// Read opens a stream to the stored file.
func (f *FilesystemAdapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("blob file not found: %w", err)
	}
	return file, nil
}

// Delete removes a specific blob from disk.
func (f *FilesystemAdapter) Delete(ctx context.Context, storagePath string) error {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete blob: %w", err)
	}
	return nil
}

// DeleteExecution removes all blobs belonging to a specific execution.
func (f *FilesystemAdapter) DeleteExecution(ctx context.Context, executionID string) error {
	if executionID == "" || executionID == "." || executionID == ".." {
		return fmt.Errorf("invalid execution ID for deletion")
	}
	executionID = sanitizePathComponent(executionID)
	execDir := filepath.Join(f.baseDir, executionID)

	// Ensure path is strictly inside baseDir
	if !strings.HasPrefix(filepath.Clean(execDir), f.baseDir) {
		return fmt.Errorf("security violation: path traversal detected")
	}

	if err := os.RemoveAll(execDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete execution directory: %w", err)
	}
	return nil
}

func (f *FilesystemAdapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("presigned URLs are not supported for filesystem storage")
}

func (f *FilesystemAdapter) GetFilePath(storagePath string) (string, bool) {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return "", false
	}
	return fullPath, true
}

func (f *FilesystemAdapter) resolveAndValidate(storagePath string) (string, error) {
	cleanRel := filepath.Clean(filepath.FromSlash(storagePath))
	fullPath := filepath.Join(f.baseDir, cleanRel)

	if !strings.HasPrefix(fullPath, f.baseDir) {
		return "", fmt.Errorf("security violation: path traversal attempt for %s", storagePath)
	}
	return fullPath, nil
}

func sanitizePathComponent(name string) string {
	cleaned := regexp.MustCompile(`[^a-zA-Z0-9_\-\.]+`).ReplaceAllString(name, "_")
	cleaned = strings.Trim(cleaned, "._-")
	if cleaned == "" {
		cleaned = "blob"
	}
	return cleaned
}
