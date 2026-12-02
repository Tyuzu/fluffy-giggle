import type { ApiClient } from '../../api/api';

export type AuthResult = {
  token: string;
  user?: unknown;
};

export type LoginCredentials = {
  identifier: string;
  password: string;
};

export type SignupCredentials = {
  email: string;
  username: string;
  password: string;
};

export type AuthService = {
  login: (credentials: LoginCredentials) => Promise<AuthResult>;
  signup: (credentials: SignupCredentials) => Promise<AuthResult>;
};

export function createAuthService(api: ApiClient): AuthService {
  return {
    login: (credentials) => api.post<AuthResult>('/auth/login', credentials),
    signup: (credentials) => api.post<AuthResult>('/auth/signup', credentials),
  };
}
