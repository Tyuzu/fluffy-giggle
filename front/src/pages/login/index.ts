import { createElement, clearAndMount } from '../../core/dom';
import type { AuthService } from '../../services/auth';
import type { Store } from '../../state/store';
import type { PubSub } from '../../state/pubsub';
import type { AppEvents, AppState, RouteContext } from '../../types/types';
import type { Router } from '../../routes/router';

export type LoginDeps = {
  auth: AuthService;
  store: Store<AppState>;
  bus: PubSub<AppEvents>;
  router: Router;
};

export function createMount(deps: LoginDeps) {
  return (target: HTMLElement, _ctx: RouteContext): void => {
    let submitting = false;
    const form = createElement('form', { className: 'login-card', onSubmit: async (event: SubmitEvent) => {
      event.preventDefault();
      if (submitting) return;
      submitting = true;
      const data = new FormData(event.currentTarget as HTMLFormElement);
      const credentials = {
        identifier: String(data.get('identifier') ?? '').trim(),
        password: String(data.get('password') ?? ''),
      };
      try {
        const result = await deps.auth.login(credentials);
        deps.store.setState((prev) => ({ ...prev, token: result.token, user: result.user ?? null }));
        deps.bus.emit('auth:login', { token: result.token, user: result.user });
        deps.bus.emit('notify', { type: 'success', message: 'Signed in successfully' });
        void deps.router.navigate(deps.router.consumeRedirectAfterLogin('/'), true);
      } catch {
        // API system reports request errors through the notification bus.
      } finally {
        submitting = false;
      }
    } },
      createElement('div', null,
        createElement('p', { className: 'eyebrow' }, 'Welcome back'),
        createElement('h1', null, 'Sign in'),
      ),
      createElement('label', { className: 'field' },
        createElement('span', null, 'Username or email'),
        createElement('input', { name: 'identifier', type: 'text', required: true, autocomplete: 'username', placeholder: 'Username or email' }),
      ),
      createElement('label', { className: 'field' },
        createElement('span', null, 'Password'),
        createElement('input', { name: 'password', type: 'password', required: true, autocomplete: 'current-password', placeholder: '••••••••' }),
      ),
      createElement('button', { type: 'submit', className: 'primary-button', attrs: { 'aria-label': 'Sign in' } }, 'Sign in'),
      createElement('p', { className: 'form-footer' },
        'Need an account? ',
        createElement('a', { href: '/signup', 'data-link': '', className: 'text-link' }, 'Sign up'),
      ),
    );
    clearAndMount(target, form);
  };
}
