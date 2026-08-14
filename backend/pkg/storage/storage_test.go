package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"testing"
)

func TestFilesystemAdapter(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_blob_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	adapter, err := NewFilesystemAdapter(tempDir)
	if err != nil {
		t.Fatalf("failed to init filesystem adapter: %v", err)
	}

	ctx := context.Background()
	execID := "exec_test_123"
	fileID := "test_file_abc"

	// Create test payload with deterministic bytes
	payloadSize := 1024 * 512 // 512 KB
	payload := make([]byte, payloadSize)
	for i := range payload {
		payload[i] = byte(i % 256)
	}
	expectedHash := sha256.Sum256(payload)

	// Test Write
	storagePath, size, err := adapter.Write(ctx, execID, fileID, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if size != int64(payloadSize) {
		t.Errorf("expected size %d, got %d", payloadSize, size)
	}

	// Test Read & Hash Verification
	reader, err := adapter.Read(ctx, storagePath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	readData, err := io.ReadAll(reader)
	_ = reader.Close() // Close before deletion (Windows file locking requirement)

	if err != nil {
		t.Fatalf("reading stream failed: %v", err)
	}
	if len(readData) != payloadSize {
		t.Errorf("read length mismatch: expected %d, got %d", payloadSize, len(readData))
	}

	readHash := sha256.Sum256(readData)
	if hex.EncodeToString(readHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Errorf("SHA256 hash mismatch! Data corrupted during storage")
	}

	// Test DeleteExecution
	if err := adapter.DeleteExecution(ctx, execID); err != nil {
		t.Fatalf("DeleteExecution failed: %v", err)
	}

	// Verify file is gone
	_, err = adapter.Read(ctx, storagePath)
	if err == nil {
		t.Errorf("expected error reading deleted file, got nil")
	}
}

func TestMemoryAdapter(t *testing.T) {
	adapter := NewMemoryAdapter()
	ctx := context.Background()

	data := []byte("Hello Autoyetu First-Class Binary Files!")
	path, size, err := adapter.Write(ctx, "exec_mem", "file1", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if size != int64(len(data)) {
		t.Errorf("size mismatch: %d != %d", size, len(data))
	}

	r, err := adapter.Read(ctx, path)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	defer r.Close()

	out, _ := io.ReadAll(r)
	if string(out) != string(data) {
		t.Errorf("content mismatch: %s != %s", string(out), string(data))
	}
}

func TestSaveAndReadStream(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_manager_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fs, _ := NewFilesystemAdapter(tempDir)
	SetDefaultAdapter(fs)

	ctx := context.Background()
	content := []byte("Invoice Content in PDF Format")

	binObj, err := SaveStream(ctx, "exec_mgmt", "fatura.pdf", "application/pdf", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("SaveStream failed: %v", err)
	}

	if binObj.FileName != "fatura.pdf" {
		t.Errorf("expected fatura.pdf, got %s", binObj.FileName)
	}
	if binObj.FileExtension != "pdf" {
		t.Errorf("expected pdf extension, got %s", binObj.FileExtension)
	}
	if binObj.FileSize != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), binObj.FileSize)
	}

	r, err := ReadStream(ctx, binObj.StoragePath)
	if err != nil {
		t.Fatalf("ReadStream failed: %v", err)
	}
	defer r.Close()

	readBytes, _ := io.ReadAll(r)
	if string(readBytes) != string(content) {
		t.Errorf("read content mismatch")
	}
}
