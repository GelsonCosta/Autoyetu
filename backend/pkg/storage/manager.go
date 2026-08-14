package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

var (
	defaultAdapter StorageAdapter
	adapterMu      sync.RWMutex
)

func init() {
	// Initialize default local filesystem storage in ./data/blobs or from env
	blobDir := os.Getenv("AUTOYETU_BLOB_DIR")
	if blobDir == "" {
		blobDir = "./data/blobs"
	}
	fs, err := NewFilesystemAdapter(blobDir)
	if err == nil {
		defaultAdapter = fs
	} else {
		defaultAdapter = NewMemoryAdapter()
	}
}

// GetDefaultAdapter returns the active storage adapter.
func GetDefaultAdapter() StorageAdapter {
	adapterMu.RLock()
	defer adapterMu.RUnlock()
	return defaultAdapter
}

// SetDefaultAdapter overrides the global storage adapter.
func SetDefaultAdapter(adapter StorageAdapter) {
	adapterMu.Lock()
	defer adapterMu.Unlock()
	defaultAdapter = adapter
}

// SaveStream writes an incoming binary stream using the default storage adapter and returns a populated BinaryObject.
func SaveStream(ctx context.Context, executionID, fileName, mimeType string, reader io.Reader) (BinaryObject, error) {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return BinaryObject{}, fmt.Errorf("no storage adapter configured")
	}

	tempObj := NewBinaryObject(fileName, mimeType, 0, adapter.Name(), "", executionID)
	storagePath, size, err := adapter.Write(ctx, executionID, tempObj.ID, reader)
	if err != nil {
		return BinaryObject{}, fmt.Errorf("failed to save binary stream: %w", err)
	}

	tempObj.StoragePath = storagePath
	tempObj.FileSize = size
	return tempObj, nil
}

// ReadStream opens a read stream for a given BinaryObject or storagePath.
func ReadStream(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("no storage adapter configured")
	}
	return adapter.Read(ctx, storagePath)
}

// DeleteBlob removes a binary object from storage.
func DeleteBlob(ctx context.Context, storagePath string) error {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil
	}
	return adapter.Delete(ctx, storagePath)
}

// DeleteExecutionBlobs cleans up all blobs associated with an execution.
func DeleteExecutionBlobs(ctx context.Context, executionID string) error {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil
	}
	return adapter.DeleteExecution(ctx, executionID)
}
