import type { ApiClient } from '../../api/api';
import type { User } from '../../types/types';

export type AuthResult = {
  token: string;
  user?: User;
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

export type ProfileUpdate = {
  email: string;
  username: string;
  password?: string;
};

export type SessionResult = {
  token: string;
  user: User;
};

export type LogoutResult = { loggedOut: boolean };
export type DeleteResult = { deleted: boolean };

export type PublicProfile = {
  id: string;
  username: string;
};

export type AuthService = {
  login: (credentials: LoginCredentials) => Promise<AuthResult>;
  signup: (credentials: SignupCredentials) => Promise<AuthResult>;
  me: () => Promise<SessionResult>;
  updateProfile: (profile: ProfileUpdate) => Promise<{ user: User }>;

  /** Get a public profile by username (user IDs remain accepted by the backend) */
  getPublicProfile: (username: string) => Promise<{ user: PublicProfile }>;

  deleteProfile: () => Promise<DeleteResult>;
  logout: () => Promise<LogoutResult>;
};

export function createAuthService(api: ApiClient): AuthService {
  return {
    login: (credentials) => api.post<AuthResult>('/auth/login', credentials, { credentials: 'include' }),
    signup: (credentials) => api.post<AuthResult>('/auth/signup', credentials, { credentials: 'include' }),
    me: () => api.get<SessionResult>('/auth/me', { credentials: 'include' }),
    updateProfile: (profile) => api.patch<{ user: User }>('/auth/me', profile, { credentials: 'include' }),
    getPublicProfile: (username) => api.get<{ user: PublicProfile }>(`/users/${encodeURIComponent(username)}/profile`, { credentials: 'include' }),
    deleteProfile: () => api.delete<DeleteResult>('/auth/me', undefined, { credentials: 'include' }),
    logout: () => api.post<LogoutResult>('/auth/logout', undefined, { credentials: 'include' }),
  };
}
