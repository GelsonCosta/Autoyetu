export interface Folder {
  id: string;
  name: string;
  parent_folder_id: string | null;
  workspace_id: string;
  created_at: string;
  updated_at: string;
}

export interface FolderListResponse {
  folders: Folder[];
  ancestors: Folder[];
}
