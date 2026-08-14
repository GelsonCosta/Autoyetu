package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"
)

// MemoryAdapter stores binary objects entirely in RAM for unit testing or ultra-fast transient operations.
type MemoryAdapter struct {
	mu    sync.RWMutex
	blobs map[string][]byte
}

func NewMemoryAdapter() *MemoryAdapter {
	return &MemoryAdapter{
		blobs: make(map[string][]byte),
	}
}

func (m *MemoryAdapter) Name() string {
	return "memory"
}

func (m *MemoryAdapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	var buf bytes.Buffer
	n, err := io.Copy(&buf, reader)
	if err != nil {
		return "", 0, fmt.Errorf("memory adapter write error: %w", err)
	}

	storagePath := fmt.Sprintf("%s/%s.bin", executionID, fileID)

	m.mu.Lock()
	m.blobs[storagePath] = buf.Bytes()
	m.mu.Unlock()

	return storagePath, n, nil
}

func (m *MemoryAdapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	m.mu.RLock()
	data, exists := m.blobs[storagePath]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("memory blob not found: %s", storagePath)
	}

	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *MemoryAdapter) Delete(ctx context.Context, storagePath string) error {
	m.mu.Lock()
	delete(m.blobs, storagePath)
	m.mu.Unlock()
	return nil
}

func (m *MemoryAdapter) DeleteExecution(ctx context.Context, executionID string) error {
	prefix := executionID + "/"
	m.mu.Lock()
	for k := range m.blobs {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(m.blobs, k)
		}
	}
	m.mu.Unlock()
	return nil
}

func (m *MemoryAdapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("presigned URLs not supported for memory adapter")
}

func (m *MemoryAdapter) GetFilePath(storagePath string) (string, bool) {
	return "", false
}
