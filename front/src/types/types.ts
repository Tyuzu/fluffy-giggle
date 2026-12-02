export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

export type ApiFetchOptions = {
  auth?: boolean;
  signal?: AbortSignal;
  credentials?: RequestCredentials;
  headers?: Record<string, string>;
  cacheTtlMs?: number;
};

export type RouteContext = {
  path: string;
  params: Record<string, string>;
  query: URLSearchParams;
  signal: AbortSignal;
};

export type GuardResult = true | string;
export type RouteGuard = (ctx: RouteContext) => Promise<GuardResult> | GuardResult;
export type RouteMountFn = (target: HTMLElement, ctx: RouteContext) => (() => void) | void | Promise<(() => void) | void>;

export type RouteDef = {
  path: string;
  guards?: RouteGuard[];
  keepCacheOnLeave?: boolean;
  load: () => Promise<{ mount: RouteMountFn }>;
};

export type AppEvents = {
  'auth:login': { token: string; user?: User };
  'auth:logout': void;
  'auth:unauthorized': void;
  notify: { type?: 'success' | 'error' | 'info'; message: string };
  'route:navigated': RouteContext;
};

export type User = {
  id: string;
  email: string;
  username: string;
};

export type AppState = {
  token: string | null;
  user: User | null;
};
