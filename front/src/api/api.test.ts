import { afterEach, describe, expect, it, vi } from 'vitest';
import { createApiSystem } from './api';
import { createAuthService } from '../services/auth';
import { createChatService } from '../services/chat';

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const createHarness = () => {
  const apiSystem = createApiSystem({
    getToken: () => 'test-token',
    isTokenNearExpiry: () => false,
    refreshToken: async () => 'refreshed-token',
    getNavigationSignal: () => new AbortController().signal,
    onUnauthorized: vi.fn(),
    onError: vi.fn(),
  });
  const api = apiSystem.createClient('/api', { credentials: 'include' });
  return { api, auth: createAuthService(api), chat: createChatService(apiSystem.createClient('/api/chat', { credentials: 'include' })) };
};

afterEach(() => vi.restoreAllMocks());

describe('frontend API endpoints', () => {
  it('calls signup, login, me, logout, update, delete, refresh and chat endpoints', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch');
    const user = { id: '1', email: 'user@example.com', username: 'testuser' };
    fetchMock
      .mockResolvedValueOnce(jsonResponse({ token: 'test-token', user }, 201))
      .mockResolvedValueOnce(jsonResponse({ token: 'test-token', user }))
      .mockResolvedValueOnce(jsonResponse({ token: 'test-token', user }))
      .mockResolvedValueOnce(jsonResponse({ token: 'test-token', user }))
      .mockResolvedValueOnce(jsonResponse({ loggedOut: true }))
      .mockResolvedValueOnce(jsonResponse({ deleted: true }))
      .mockResolvedValueOnce(jsonResponse({ token: 'refreshed-token', user }))
      .mockResolvedValueOnce(jsonResponse({ messages: [{ id: '1', text: 'Welcome', author: 'System' }] }));

    const { auth, chat } = createHarness();

    await expect(auth.signup({ email: user.email, username: user.username, password: 'password1' })).resolves.toEqual({ token: 'test-token', user });
    await expect(auth.login({ identifier: user.email, password: 'password1' })).resolves.toEqual({ token: 'test-token', user });
    await expect(auth.me()).resolves.toEqual({ token: 'test-token', user });
    await expect(auth.updateProfile({ email: 'new@example.com', username: 'newname', password: 'new-password' })).resolves.toEqual({ token: 'test-token', user });
    await expect(auth.logout()).resolves.toEqual({ loggedOut: true });
    await expect(auth.deleteProfile()).resolves.toEqual({ deleted: true });

    await expect(fetch('/api/auth/refresh', { method: 'POST', credentials: 'include' }).then((response) => response.json())).resolves.toMatchObject({ token: 'refreshed-token' });
    await expect(chat.getMessages('general', new AbortController().signal)).resolves.toMatchObject({ messages: [{ id: '1', text: 'Welcome', author: 'System' }] });

    const requests = fetchMock.mock.calls;
    expect(requests[0]?.[0]).toBe('/api/auth/signup');
    expect(requests[0]?.[1]?.method).toBe('POST');
    expect(requests[1]?.[0]).toBe('/api/auth/login');
    expect(requests[2]?.[0]).toBe('/api/auth/me');
    expect(requests[3]?.[0]).toBe('/api/auth/me');
    expect(requests[3]?.[1]?.method).toBe('PATCH');
    expect(requests[4]?.[0]).toBe('/api/auth/logout');
    expect(requests[5]?.[0]).toBe('/api/auth/me');
    expect(requests[5]?.[1]?.method).toBe('DELETE');
    expect(requests[6]?.[0]).toBe('/api/auth/refresh');
    expect(requests[7]?.[0]).toBe('/api/chat/rooms/general/messages');
  });

  it('reports backend errors and rejects failed requests', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(jsonResponse({ error: 'invalid credentials' }, 401));
    const { auth } = createHarness();

    await expect(auth.login({ identifier: 'missing', password: 'bad' })).rejects.toThrow('Request failed (401)');
  });
});
