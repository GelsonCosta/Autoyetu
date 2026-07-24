export interface Credential {
  id: string;
  name: string;
  value: string;
  type: string;
  user_id: number;
  created_at: string;
  updated_at: string;
}

export interface CredentialListResponse {
  credentials: Credential[];
}
