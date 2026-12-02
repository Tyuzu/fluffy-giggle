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

export type SessionResult = {
  token: string;
  user: unknown;
};

export type LogoutResult = {
  loggedOut: boolean;
};

export type AuthService = {
  login: (credentials: LoginCredentials) => Promise<AuthResult>;
  signup: (credentials: SignupCredentials) => Promise<AuthResult>;
  me: () => Promise<SessionResult>;
  logout: () => Promise<LogoutResult>;
};

export function createAuthService(api: ApiClient): AuthService {
  return {
    login: (credentials) => api.post<AuthResult>('/auth/login', credentials, { credentials: 'include' }),
    signup: (credentials) => api.post<AuthResult>('/auth/signup', credentials, { credentials: 'include' }),
    me: () => api.get<SessionResult>('/auth/me', { credentials: 'include' }),
    logout: () => api.post<LogoutResult>('/auth/logout', undefined, { credentials: 'include' }),
  };
}
