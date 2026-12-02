import type { ApiFetchOptions, HttpMethod } from '../types/types';

export type ApiDeps = {
  getToken: () => string | null;
  isTokenNearExpiry: (token: string) => boolean;
  refreshToken: () => Promise<string | null>;
  getNavigationSignal: () => AbortSignal;
  onUnauthorized: () => void;
  onError: (message: string) => void;
};

export type ApiRequestContext = {
  url: string;
  method: HttpMethod;
  body?: unknown;
  options: ApiFetchOptions;
};

export type ApiMiddleware = (
  context: ApiRequestContext,
  next: () => Promise<unknown>,
) => Promise<unknown>;

export type ApiClient = {
  fetch<T = unknown>(path: string, method?: HttpMethod, body?: unknown, options?: ApiFetchOptions): Promise<T>;
  get<T = unknown>(path: string, options?: ApiFetchOptions): Promise<T>;
  post<T = unknown>(path: string, body?: unknown, options?: ApiFetchOptions): Promise<T>;
  put<T = unknown>(path: string, body?: unknown, options?: ApiFetchOptions): Promise<T>;
  patch<T = unknown>(path: string, body?: unknown, options?: ApiFetchOptions): Promise<T>;
  delete<T = unknown>(path: string, body?: unknown, options?: ApiFetchOptions): Promise<T>;
};

export function createApiSystem(deps: ApiDeps) {
  let inflightRefresh: Promise<string | null> | null = null;
  const cache = new Map<string, { expiresAt: number; data: unknown }>();
  let middleware: ApiMiddleware[] = [];

  const refresh = () => {
    if (!inflightRefresh) {
      inflightRefresh = deps.refreshToken().finally(() => { inflightRefresh = null; });
    }
    return inflightRefresh;
  };

  const use = (...items: ApiMiddleware[]) => { middleware = [...middleware, ...items]; };
  const clearRouteCache = () => cache.clear();

  const createClient = (baseUrl: string, defaultOpts: ApiFetchOptions = {}): ApiClient => {
    const request = async <T>(path: string, method: HttpMethod = 'GET', body?: unknown, options: ApiFetchOptions = {}): Promise<T> => {
      const merged = { ...defaultOpts, ...options };
      const url = `${baseUrl}${path}`;
      const cacheKey = `GET:${url}`;

      if (method === 'GET' && merged.cacheTtlMs && merged.cacheTtlMs > 0) {
        const cached = cache.get(cacheKey);
        if (cached && cached.expiresAt > Date.now()) return cached.data as T;
      }

      const dispatch = async (index: number): Promise<unknown> => {
        if (index === middleware.length) return executeRequest();
        return middleware[index]?.({ url, method, body, options: merged }, () => dispatch(index + 1));
      };

      let token = deps.getToken();
      const executeRequest = async (): Promise<T> => {
        if (merged.auth !== false && token && deps.isTokenNearExpiry(token)) token = await refresh();

        const execute = async (retry: boolean): Promise<Response> => {
          const headers = new Headers(merged.headers);
          let serializedBody: BodyInit | undefined;
          if (body !== undefined) {
            if (body instanceof FormData) serializedBody = body;
            else {
              headers.set('Content-Type', 'application/json');
              serializedBody = JSON.stringify(body);
            }
          }
          if (merged.auth !== false && token) headers.set('Authorization', `Bearer ${token}`);

          const response = await fetch(url, {
            method,
            headers,
            body: method === 'GET' ? undefined : serializedBody,
            credentials: merged.credentials,
            signal: merged.signal ?? deps.getNavigationSignal(),
          });

          if (response.status === 401 && !retry) {
            const refreshed = await refresh();
            if (refreshed) {
              token = refreshed;
              return execute(true);
            }
            deps.onUnauthorized();
          }
          return response;
        };

        let response: Response;
        try {
          response = await execute(false);
        } catch (error) {
          if (error instanceof DOMException && error.name === 'AbortError') throw error;
          deps.onError(error instanceof Error ? error.message : 'Network request failed');
          throw error;
        }

        if (!response.ok) {
          if (response.status === 401) deps.onUnauthorized();
          const message = `Request failed (${response.status})`;
          deps.onError(message);
          throw new Error(message);
        }

        if (method !== 'GET') cache.clear();
        if (response.status === 204) return undefined as T;
        const data = await response.json() as T;
        if (method === 'GET' && merged.cacheTtlMs && merged.cacheTtlMs > 0) {
          cache.set(cacheKey, { expiresAt: Date.now() + merged.cacheTtlMs, data });
        }
        return data;
      };

      return dispatch(0) as Promise<T>;
    };

    return {
      fetch: request,
      get: (path, options) => request(path, 'GET', undefined, options),
      post: (path, body, options) => request(path, 'POST', body, options),
      put: (path, body, options) => request(path, 'PUT', body, options),
      patch: (path, body, options) => request(path, 'PATCH', body, options),
      delete: (path, body, options) => request(path, 'DELETE', body, options),
    };
  };

  return { createClient, clearRouteCache, use };
}
