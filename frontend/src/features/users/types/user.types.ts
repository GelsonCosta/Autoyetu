export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  email_verified: boolean;
  avatar_url?: string;
  created_at: string;
  updated_at: string;
}

export interface Pagination {
  total_items: number;
  total_pages: number;
  current_page: number;
  limit: number;
}

export interface UserListResponse {
  users: User[];
  page?: number;
  limit?: number;
  total?: number;
  totalPages?: number;
  pagination?: Pagination;
}
