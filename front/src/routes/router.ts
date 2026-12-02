import type { RouteContext, RouteDef } from '../types/types';

export type RouterOptions = {
  routes: RouteDef[];
  container: HTMLElement;
  loginPath: string;
  onBeforeNavigate?: (keepCacheOnLeave: boolean) => void;
  onNavigated?: (ctx: RouteContext) => void;
};

export type Router = {
  navigate(to: string, replace?: boolean): Promise<void>;
  start(): Promise<void>;
  getSignal(): AbortSignal;
  setRedirectAfterLogin(path: string): void;
  consumeRedirectAfterLogin(fallback?: string): string;
};

export function createRouter(options: RouterOptions): Router {
  let navController = new AbortController();
  let cleanupView: (() => void) | void;
  let redirectAfterLogin: string | null = null;

  const compile = (path: string) => {
    if (path === '*') return { regex: /.*/, keys: [] as string[] };
    const keys: string[] = [];
    const source = path.split('/').filter(Boolean).map((segment) => {
      if (segment.startsWith(':')) {
        keys.push(segment.slice(1));
        return '([^/]+)';
      }
      return segment.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }).join('/');
    return { regex: new RegExp(`^/${source}/?$`), keys };
  };

  const navigate = async (to: string, replace = false): Promise<void> => {
    navController.abort();
    navController = new AbortController();
    const signal = navController.signal;
    const url = new URL(to, window.location.origin);
    if (replace) history.replaceState({}, '', `${url.pathname}${url.search}${url.hash}`);
    else history.pushState({}, '', `${url.pathname}${url.search}${url.hash}`);

    const path = url.pathname;
    let matched: RouteDef | undefined;
    const params: Record<string, string> = {};
    for (const route of options.routes) {
      const compiled = compile(route.path);
      const match = path.match(compiled.regex);
      if (match) {
        matched = route;
        compiled.keys.forEach((key, index) => {
          const value = match[index + 1];
          if (value !== undefined) params[key] = decodeURIComponent(value);
        });
        break;
      }
    }
    const route = matched ?? options.routes.find((item) => item.path === '*');
    if (!route) return;

    const ctx: RouteContext = { path, params, query: url.searchParams, signal };
    for (const guard of route.guards ?? []) {
      const result = await guard(ctx);
      if (result !== true) {
        if (result === options.loginPath) redirectAfterLogin = `${url.pathname}${url.search}`;
        await navigate(result, true);
        return;
      }
    }

    options.onBeforeNavigate?.(Boolean(route.keepCacheOnLeave));
    const mod = await route.load();
    if (signal.aborted) return;
    if (typeof cleanupView === 'function') cleanupView();
    const cleanup = await mod.mount(options.container, ctx);
    cleanupView = typeof cleanup === 'function' ? cleanup : undefined;
    options.onNavigated?.(ctx);
  };

  const start = async () => {
    document.addEventListener('click', (event) => {
      const target = (event.target as HTMLElement).closest('a[data-link]') as HTMLAnchorElement | null;
      if (!target) return;
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return;
      event.preventDefault();
      void navigate(target.href);
    });
    window.addEventListener('popstate', () => {
      void navigate(window.location.pathname + window.location.search, true);
    });
    await navigate(window.location.pathname + window.location.search);
  };

  return {
    navigate,
    start,
    getSignal: () => navController.signal,
    setRedirectAfterLogin: (path) => { redirectAfterLogin = path; },
    consumeRedirectAfterLogin: (fallback = '/') => {
      const path = redirectAfterLogin ?? fallback;
      redirectAfterLogin = null;
      return path;
    },
  };
}
