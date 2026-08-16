package google_drive

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Google Drive triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = driveIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (2)
	r.Register(GetOnFileChangedDescriptor(icon), ExecuteOnFileChanged)
	r.Register(GetOnFolderChangedDescriptor(icon), ExecuteOnFolderChanged)

	// File Actions (8)
	r.Register(GetCopyFileDescriptor(icon), ExecuteCopyFile)
	r.Register(GetCreateFileFromTextDescriptor(icon), ExecuteCreateFileFromText)
	r.Register(GetDeleteFileDescriptor(icon), ExecuteDeleteFile)
	r.Register(GetDownloadFileDescriptor(icon), ExecuteDownloadFile)
	r.Register(GetMoveFileDescriptor(icon), ExecuteMoveFile)
	r.Register(GetShareFileDescriptor(icon), ExecuteShareFile)
	r.Register(GetUpdateFileDescriptor(icon), ExecuteUpdateFile)
	r.Register(GetUploadFileDescriptor(icon), ExecuteUploadFile)

	// Folder Actions (3)
	r.Register(GetCreateFolderDescriptor(icon), ExecuteCreateFolder)
	r.Register(GetDeleteFolderDescriptor(icon), ExecuteDeleteFolder)
	r.Register(GetShareFolderDescriptor(icon), ExecuteShareFolder)

	// Shared Drive Actions (5)
	r.Register(GetCreateSharedDriveDescriptor(icon), ExecuteCreateSharedDrive)
	r.Register(GetDeleteSharedDriveDescriptor(icon), ExecuteDeleteSharedDrive)
	r.Register(GetGetSharedDriveDescriptor(icon), ExecuteGetSharedDrive)
	r.Register(GetGetManySharedDrivesDescriptor(icon), ExecuteGetManySharedDrives)
	r.Register(GetUpdateSharedDriveDescriptor(icon), ExecuteUpdateSharedDrive)

	// Search Actions (1)
	r.Register(GetSearchFilesAndFoldersDescriptor(icon), ExecuteSearchFilesAndFolders)
}
