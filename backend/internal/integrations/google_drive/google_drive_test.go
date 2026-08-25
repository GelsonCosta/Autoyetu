package google_drive

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestGoogleDriveDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://drive.google.com/icon.svg")

	expectedTypes := []string{
		"GOOGLE_DRIVE_ON_FILE_CHANGED",
		"GOOGLE_DRIVE_ON_FOLDER_CHANGED",
		"GOOGLE_DRIVE_TRIGGER_ON_FOLDER_FILE",
		"GOOGLE_DRIVE_TRIGGER_ON_FILE_DELETED",
		"GOOGLE_DRIVE_COPY_FILE",
		"GOOGLE_DRIVE_CREATE_FILE_FROM_TEXT",
		"GOOGLE_DRIVE_DELETE_FILE",
		"GOOGLE_DRIVE_DOWNLOAD_FILE",
		"GOOGLE_DRIVE_EXPORT_FILE",
		"GOOGLE_DRIVE_MOVE_FILE",
		"GOOGLE_DRIVE_SHARE_FILE",
		"GOOGLE_DRIVE_UPDATE_FILE",
		"GOOGLE_DRIVE_UPLOAD_FILE",
		"GOOGLE_DRIVE_CREATE_SHORTCUT",
		"GOOGLE_DRIVE_CREATE_FOLDER",
		"GOOGLE_DRIVE_DELETE_FOLDER",
		"GOOGLE_DRIVE_SHARE_FOLDER",
		"GOOGLE_DRIVE_MANAGE_PERMISSIONS",
		"GOOGLE_DRIVE_LIST_PERMISSIONS",
		"GOOGLE_DRIVE_CREATE_SHARED_DRIVE",
		"GOOGLE_DRIVE_DELETE_SHARED_DRIVE",
		"GOOGLE_DRIVE_GET_SHARED_DRIVE",
		"GOOGLE_DRIVE_GET_MANY_SHARED_DRIVES",
		"GOOGLE_DRIVE_UPDATE_SHARED_DRIVE",
		"GOOGLE_DRIVE_SEARCH",
		"GOOGLE_DRIVE_ADVANCED_SEARCH",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://drive.google.com/icon.svg" {
			t.Errorf("expected icon https://drive.google.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestGetExtensionForMime(t *testing.T) {
	tests := []struct {
		mime string
		ext  string
	}{
		{"application/pdf", ".pdf"},
		{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".docx"},
		{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", ".xlsx"},
		{"text/csv", ".csv"},
		{"text/plain", ".txt"},
		{"application/vnd.oasis.opendocument.text", ".odt"},
		{"unknown/mime", ".bin"},
	}

	for _, tt := range tests {
		got := getExtensionForMime(tt.mime)
		if got != tt.ext {
			t.Errorf("getExtensionForMime(%s) = %s; want %s", tt.mime, got, tt.ext)
		}
	}
}
