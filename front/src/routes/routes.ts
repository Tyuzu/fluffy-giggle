import type { Store } from '../state/store';
import type { PubSub } from '../state/pubsub';
import type { Router } from './router';
import type { AppEvents, AppState, RouteDef, RouteGuard } from '../types/types';
import type { AuthService } from '../services/auth';
import type { ChatService } from '../services/chat';
import type { MarketplaceService } from '../services/marketplace';
import { createRouteMiddlewarePipeline } from './routeMiddleware';
import { createLogRouteMiddleware } from './routeHandlers';

export type RoutesDeps = {
  getToken: () => string | null;
  loginPath: string;
  auth: AuthService;
  chat: ChatService;
  store: Store<AppState>;
  bus: PubSub<AppEvents>;
  router: Router;
  marketplace: MarketplaceService;
};

export function createRoutes(deps: RoutesDeps): RouteDef[] {
  const authGuard: RouteGuard = (ctx) => {
    const middleware = createRouteMiddlewarePipeline();
    middleware.use(createLogRouteMiddleware());
    void middleware.run(ctx, () => Promise.resolve(deps.getToken() ? true : deps.loginPath));
    return deps.getToken() ? true : deps.loginPath;
  };

  return [
    { path: '/', load: () => import('../pages/home') },
    {
      path: '/login',
      load: () =>
        import('../pages/login').then((module) => ({
          mount: module.createMount({ auth: deps.auth, store: deps.store, bus: deps.bus, router: deps.router }),
        })),
    },
    {
      path: '/profile',
      guards: [authGuard],
      load: () =>
        import('../pages/profile').then((module) => ({
          mount: module.createMount({ auth: deps.auth, store: deps.store, bus: deps.bus, router: deps.router }),
        })),
    },
    {
      path: '/chat/:roomId',
      guards: [authGuard],
      keepCacheOnLeave: true,
      load: () =>
        import('../pages/chatRoom').then((module) => ({
          mount: module.createMount(deps.chat),
        })),
    },
    {
      path: '/signup',
      load: () =>
        import('../pages/signup').then((module) => ({
          mount: module.createMount({ auth: deps.auth, store: deps.store, bus: deps.bus, router: deps.router }),
        })),
    },
    {
      path: '/users/:username/profile',
      guards: [authGuard],
      load: () =>
        import('../pages/publicProfile').then((module) => ({
          mount: module.createMount({ auth: deps.auth, router: deps.router }),
        })),
    },
    {
      path: '/marketplace',
      guards: [authGuard],
      load: () =>
        import('../pages/marketplace').then((module) => ({
          mount: module.createMount(deps.marketplace),
        })),
    },
    {
      path: '/events',
      guards: [authGuard],
      load: () =>
        import('../pages/events').then((module) => ({
          mount: module.createMount(deps.marketplace),
        })),
    },
    {
      path: '/purchases',
      guards: [authGuard],
      load: () =>
        import('../pages/purchases').then((module) => ({
          mount: module.createMount(deps.marketplace),
        })),
    },
    { path: '*', load: () => import('../pages/notFound') },
  ];
}
