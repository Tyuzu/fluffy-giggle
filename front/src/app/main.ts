import '../styles/global.css';
import { createAppStore } from '../state/appState';
import { createPubSub } from '../state/pubsub';
import { createApiSystem } from '../api/api';
import { createRouter } from '../routes/router';
import type { Router } from '../routes/router';
import type { AppEvents } from '../types/types';
import { createLayout } from '../ui/layout';
import { createAuthButton } from '../ui/authButton';
import { createNotify } from '../ui/notify';
import { createRoutes } from '../routes/routes';
import { loggingMiddleware } from '../middleware/apiMiddleware';
import { createAuthService } from '../services/auth';
import { createChatService } from '../services/chat';
import { createMarketplaceService } from '../services/marketplace';

const store = createAppStore();
const bus = createPubSub<AppEvents>();

const readExpiry = (token: string): number => {
  try {
    const encoded = token.split('.')[1];
    if (!encoded) return 0;
    const payload = JSON.parse(atob(encoded.replace(/-/g, '+').replace(/_/g, '/'))) as { exp?: number };
    return typeof payload.exp === 'number' ? payload.exp * 1000 : 0;
  } catch {
    return 0;
  }
};

let router: Router;
const apiSystem = createApiSystem({
  getToken: () => store.getState().token,
  isTokenNearExpiry: (token) => {
    const expiry = readExpiry(token);
    return expiry > 0 && expiry - Date.now() < 2 * 60 * 1000;
  },
  refreshToken: async () => {
    try {
      const result = await fetch('/api/auth/refresh', { method: 'POST', credentials: 'include' });
      if (!result.ok) return null;
      const data = await result.json() as { token: string };
      store.setState((prev) => ({ ...prev, token: data.token }));
      return data.token;
    } catch {
      return null;
    }
  },
  getNavigationSignal: () => router.getSignal(),
  onUnauthorized: () => bus.emit('auth:unauthorized', undefined),
  onError: (message) => bus.emit('notify', { type: 'error', message }),
});
apiSystem.use(loggingMiddleware);

const api = apiSystem.createClient('/api', { credentials: 'include' });
const chatApi = apiSystem.createClient('/api/chat', { credentials: 'include' });

const authService = createAuthService(api);
const chatService = createChatService(chatApi);
const marketplaceService = createMarketplaceService(api);

const root = document.getElementById('root') ?? document.getElementById('app');
if (!root) throw new Error('Application root element was not found');

const authButton = createAuthButton({
  bus,
  initialAuthenticated: Boolean(store.getState().token),
  onLogin: () => { void router.navigate('/login'); },
  onLogout: () => {
    void authService.logout().finally(() => {
      store.setState((prev) => ({ ...prev, token: null, user: null }));
      bus.emit('auth:logout', undefined);
      bus.emit('notify', { type: 'info', message: 'Signed out' });
      void router.navigate('/', true);
    });
  },
});
const layout = createLayout(authButton.el);
const notify = createNotify(bus);
root.replaceChildren(layout.root, notify.el);

const routes = createRoutes({
  getToken: () => store.getState().token,
  loginPath: '/login',
  auth: authService,
  chat: chatService,
  marketplace: marketplaceService,
  store,
  bus,
  router: null as unknown as Router,
});

router = createRouter({
  routes,
  container: layout.outlet,
  loginPath: '/login',
  onBeforeNavigate: (keepCacheOnLeave) => {
    if (!keepCacheOnLeave) apiSystem.clearRouteCache();
  },
  onNavigated: (ctx) => bus.emit('route:navigated', ctx),
});

// Replace route closures' placeholder with the finalized router instance.
const finalRoutes = createRoutes({
  getToken: () => store.getState().token,
  loginPath: '/login',
  auth: authService,
  chat: chatService,
  marketplace: marketplaceService,
  store,
  bus,
  router,
});
router = createRouter({
  routes: finalRoutes,
  container: layout.outlet,
  loginPath: '/login',
  onBeforeNavigate: (keepCacheOnLeave) => {
    if (!keepCacheOnLeave) apiSystem.clearRouteCache();
  },
  onNavigated: (ctx) => bus.emit('route:navigated', ctx),
});

void authService.me()
  .then((session) => {
    if (!session.token) return;
    store.setState((prev) => ({ ...prev, token: session.token, user: session.user }));
    bus.emit('auth:login', { token: session.token, user: session.user });
  })
  .catch(() => {
    // No valid browser session yet.
  });

bus.on('auth:login', ({ token, user }) => {
  store.setState((prev) => ({ ...prev, token, user: user ?? prev.user }));
});
bus.on('auth:logout', () => {
  store.setState((prev) => ({ ...prev, token: null, user: null }));
});
bus.on('auth:unauthorized', () => {
  store.setState((prev) => ({ ...prev, token: null, user: null }));
  bus.emit('auth:logout', undefined);
  bus.emit('notify', { type: 'error', message: 'Session expired' });
  void router.navigate('/login', true);
});

void router.start();
