export interface OAuthApp {
  id: string;
  user_id: number;
  name: string;
  client_id: string;
  auth_url: string;
  token_url: string;
  scopes?: string;
  created_at: string;
  updated_at: string;
}

export interface Credential {
  id: string;
  name: string;
  value?: string;
  type: string;
  provider?: string;
  oauth_app_id?: string;
  oauth_app?: OAuthApp;
  token_expiry?: string;
  status?: "active" | "expiring_soon" | "expired";
  expires_in_days?: number;
  user_id: number;
  usage_count?: number;
  created_at: string;
  updated_at: string;
}

export interface CredentialListResponse {
  credentials: Credential[];
}
