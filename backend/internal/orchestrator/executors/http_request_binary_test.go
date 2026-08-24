package executors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestHTTPBinaryDownloadAndUpload(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_http_blob_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fs, _ := storage.NewFilesystemAdapter(tempDir)
	storage.SetDefaultAdapter(fs)

	// Create test binary data (256 KB)
	testPayload := make([]byte, 256*1024)
	for i := range testPayload {
		testPayload[i] = byte((i * 7) % 256)
	}
	expectedHash := sha256.Sum256(testPayload)

	var uploadedBytes []byte

	// Mock HTTP Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="relatorio_anual.pdf"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(testPayload)
			return
		}

		if r.Method == "POST" {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			uploadedBytes = data
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true, "bytesReceived": ` + string(rune(len(data))) + `}`))
			return
		}
	}))
	defer ts.Close()

	ctx := context.Background()
	execID := "exec_http_test_1"

	// ── 1. TEST DOWNLOAD (Streaming to Storage) ─────────────────
	downloadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
		},
		Data: map[string]any{
			"method":              "GET",
			"url":                 ts.URL,
			"responseFormat":      "binary",
			"binaryPropertyName":  "documento",
			"allowPrivateNetwork": true,
		},
	}

	resultCtx, err := HTTPRequest(ctx, downloadParams)
	if err != nil {
		t.Fatalf("HTTPRequest download failed: %v", err)
	}

	binMap, ok := resultCtx["$binary"].(map[string]any)
	if !ok || binMap["documento"] == nil {
		t.Fatalf("expected $binary.documento in output context, got: %v", resultCtx)
	}

	binObj, ok := binMap["documento"].(storage.BinaryObject)
	if !ok {
		t.Fatalf("expected storage.BinaryObject type, got %T", binMap["documento"])
	}

	if binObj.FileName != "relatorio_anual.pdf" {
		t.Errorf("expected filename relatorio_anual.pdf, got %s", binObj.FileName)
	}
	if binObj.MimeType != "application/pdf" {
		t.Errorf("expected application/pdf, got %s", binObj.MimeType)
	}
	if binObj.FileSize != int64(len(testPayload)) {
		t.Errorf("expected size %d, got %d", len(testPayload), binObj.FileSize)
	}

	// Verify content from storage
	rStream, err := storage.ReadStream(ctx, binObj.StoragePath)
	if err != nil {
		t.Fatalf("failed to read downloaded stream: %v", err)
	}
	downloadedData, _ := io.ReadAll(rStream)
	_ = rStream.Close()

	downloadHash := sha256.Sum256(downloadedData)
	if hex.EncodeToString(downloadHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("downloaded file corrupted! SHA256 mismatch")
	}

	// ── 2. TEST UPLOAD (Streaming from $binary to HTTP Server) ───
	uploadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
			"$binary": map[string]any{
				"documento": binObj,
			},
		},
		Data: map[string]any{
			"method":               "POST",
			"url":                  ts.URL,
			"sendBody":             true,
			"contentType":          "binary",
			"binaryPropertyToSend": "documento",
			"allowPrivateNetwork":  true,
		},
	}

	_, err = HTTPRequest(ctx, uploadParams)
	if err != nil {
		t.Fatalf("HTTPRequest upload failed: %v", err)
	}

	if len(uploadedBytes) != len(testPayload) {
		t.Errorf("uploaded length mismatch: expected %d, got %d", len(testPayload), len(uploadedBytes))
	}

	uploadedHash := sha256.Sum256(uploadedBytes)
	if hex.EncodeToString(uploadedHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("uploaded file corrupted! SHA256 mismatch")
	}
}
