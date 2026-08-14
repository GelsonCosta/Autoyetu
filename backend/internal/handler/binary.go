package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BinaryHandler struct {
	db *gorm.DB
}

func NewBinaryHandler(db *gorm.DB) *BinaryHandler {
	return &BinaryHandler{db: db}
}

// DownloadBinary serves a binary file belonging to an execution.
// Supports both direct stream preview (images, pdfs, audio, video) and forced download (?download=true).
func (h *BinaryHandler) DownloadBinary(c *gin.Context) {
	executionID := c.Param("id")
	fileID := c.Param("fileId")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")

	if executionID == "" || fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Execution ID and File ID are required"})
		return
	}

	// 1. Verify access to the execution & workspace
	var execution model.Execution
	query := h.db.Joins("JOIN workflows ON workflows.id = executions.workflow_id").Where("executions.id = ?", executionID)
	if userRole != "admin" || (workspaceID != "system" && workspaceID != "") {
		query = query.Where("workflows.workspace_id = ?", workspaceID)
	}

	if err := query.First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found or access denied"})
		return
	}

	// 2. Build expected storage path and retrieve file from adapter
	storagePath := filepath.ToSlash(filepath.Join(executionID, fileID+".bin"))
	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Storage adapter not configured"})
		return
	}

	// If local filesystem path is available, use http.ServeFile for automatic Range requests & caching
	if localPath, ok := adapter.GetFilePath(storagePath); ok {
		if _, err := os.Stat(localPath); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Binary file not found on disk"})
			return
		}

		fileName := c.DefaultQuery("filename", fileID)
		if !strings.Contains(fileName, ".") {
			fileName += ".bin"
		}

		mimeType := c.DefaultQuery("mime", "application/octet-stream")
		isDownload := c.DefaultQuery("download", "false") == "true"

		c.Header("Content-Type", mimeType)
		if isDownload {
			c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
		} else {
			c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
		}

		http.ServeFile(c.Writer, c.Request, localPath)
		return
	}

	// Fallback streaming via StorageAdapter.Read
	stream, err := adapter.Read(c.Request.Context(), storagePath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Binary blob not found"})
		return
	}
	defer stream.Close()

	fileName := c.DefaultQuery("filename", fileID)
	mimeType := c.DefaultQuery("mime", "application/octet-stream")
	isDownload := c.DefaultQuery("download", "false") == "true"

	c.Header("Content-Type", mimeType)
	if isDownload {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
	}

	buf := make([]byte, 64*1024)
	_, _ = io.CopyBuffer(c.Writer, stream, buf)
}
