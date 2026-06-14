export type APIResponse<T = unknown> = {
  success: boolean;
  data?: T;
  error?: string;
};

export type HealthResponse = {
  status: string;
  service: string;
};

export type User = {
  id: number;
  username: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
};

export type LoginRequest = {
  username: string;
  password: string;
};

export type LoginResponse = {
  token: string;
  user: User;
};

export type RegisterRequest = {
  username: string;
  email: string;
  password: string;
};

export type UpdateProfileRequest = {
  username?: string;
  email?: string;
};

export type PaginatedResponse<T> = {
  users: T[];
  total: number;
  page: number;
  page_size: number;
};
