import { createElement, clearAndMount } from '../../core/dom';
import type { AuthService } from '../../services/auth';
import type { Store } from '../../state/store';
import type { PubSub } from '../../state/pubsub';
import type { AppEvents, AppState, RouteContext } from '../../types/types';
import type { Router } from '../../routes/router';

export type SignupDeps = {
  auth: AuthService;
  store: Store<AppState>;
  bus: PubSub<AppEvents>;
  router: Router;
};

export function createMount(deps: SignupDeps) {
  return (target: HTMLElement, _ctx: RouteContext): void => {
    let submitting = false;
    const form = createElement('form', {
      className: 'login-card',
      onSubmit: async (event: SubmitEvent) => {
        event.preventDefault();
        if (submitting) return;
        submitting = true;

        const data = new FormData(event.currentTarget as HTMLFormElement);
        const signup = {
          email: String(data.get('email') ?? '').trim(),
          username: String(data.get('username') ?? '').trim(),
          password: String(data.get('password') ?? ''),
        };

        try {
          const result = await deps.auth.signup(signup);
          deps.store.setState((prev) => ({ ...prev, token: result.token, user: result.user ?? null }));
          deps.bus.emit('auth:login', { token: result.token, user: result.user });
          deps.bus.emit('notify', { type: 'success', message: 'Account created successfully' });
          void deps.router.navigate(deps.router.consumeRedirectAfterLogin('/'), true);
        } catch {
          // API middleware reports request errors through the notification bus.
        } finally {
          submitting = false;
        }
      },
    },
      createElement('div', null,
        createElement('p', { className: 'eyebrow' }, 'Create account'),
        createElement('h1', null, 'Sign up'),
      ),
      createElement('label', { className: 'field' },
        createElement('span', null, 'Email'),
        createElement('input', { name: 'email', type: 'email', required: true, autocomplete: 'email', placeholder: 'you@example.com' }),
      ),
      createElement('label', { className: 'field' },
        createElement('span', null, 'Username'),
        createElement('input', { name: 'username', type: 'text', required: true, minlength: 3, autocomplete: 'username', placeholder: 'Choose a username' }),
      ),
      createElement('label', { className: 'field' },
        createElement('span', null, 'Password'),
        createElement('input', { name: 'password', type: 'password', required: true, minlength: 8, autocomplete: 'new-password', placeholder: '••••••••' }),
      ),
      createElement('button', { type: 'submit', className: 'primary-button', attrs: { 'aria-label': 'Create account' } }, 'Create account'),
      createElement('p', { className: 'form-footer' },
        'Already have an account? ',
        createElement('a', { href: '/login', 'data-link': '', className: 'text-link' }, 'Sign in'),
      ),
    );

    clearAndMount(target, form);
  };
}
