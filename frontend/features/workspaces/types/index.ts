export interface Workspace {
  id: string;
  name: string;
  type: string;
  owner_id: number;
  owner?: any; // Podes tipar como User se o tipo User estiver disponível globalmente
  members?: WorkspaceMember[];
  created_at: string;
  updated_at: string;
}

export interface WorkspaceMember {
  id: string;
  workspace_id: string;
  user_id: number;
  user?: {
    id: number;
    name: string;
    email: string;
  };
  role: string;
  joined_at: string;
}
