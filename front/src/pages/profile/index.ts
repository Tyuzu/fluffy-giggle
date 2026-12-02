import { createElement, clearAndMount } from '../../core/dom';
import type { AuthService } from '../../services/auth';
import type { Store } from '../../state/store';
import type { PubSub } from '../../state/pubsub';
import type { AppEvents, AppState, RouteContext, User } from '../../types/types';
import type { Router } from '../../routes/router';

export type ProfileDeps = {
  auth: AuthService;
  store: Store<AppState>;
  bus: PubSub<AppEvents>;
  router: Router;
};

export function createMount(deps: ProfileDeps) {
  return (target: HTMLElement, _ctx: RouteContext): (() => void) | void => {
    const render = (user: User) => {
      const form = createElement('form', {
        className: 'profile-card',
        onSubmit: async (event: SubmitEvent) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget as HTMLFormElement);
          const password = String(data.get('password') ?? '');
          try {
            const result = await deps.auth.updateProfile({
              email: String(data.get('email') ?? '').trim(),
              username: String(data.get('username') ?? '').trim(),
              password,
            });
            deps.store.setState((prev) => ({ ...prev, user: result.user }));
            deps.bus.emit('auth:login', { token: deps.store.getState().token ?? '', user: result.user });
            deps.bus.emit('notify', { type: 'success', message: 'Profile updated' });
            render(result.user);
          } catch {
            // API middleware reports request errors through the notification bus.
          }
        },
      },
        createElement('div', null,
          createElement('p', { className: 'eyebrow' }, 'Account'),
          createElement('h1', null, 'Your profile'),
        ),
        createElement('label', { className: 'field' },
          createElement('span', null, 'Email'),
          createElement('input', { name: 'email', type: 'email', required: true, value: user.email, autocomplete: 'email' }),
        ),
        createElement('label', { className: 'field' },
          createElement('span', null, 'Username'),
          createElement('input', { name: 'username', type: 'text', required: true, minlength: 3, value: user.username, autocomplete: 'username' }),
        ),
        createElement('label', { className: 'field' },
          createElement('span', null, 'New password (optional)'),
          createElement('input', { name: 'password', type: 'password', minlength: 8, autocomplete: 'new-password', placeholder: 'Leave blank to keep it' }),
        ),
        createElement('button', { type: 'submit', className: 'primary-button' }, 'Save changes'),
        createElement('div', { className: 'danger-zone' },
          createElement('div', null,
            createElement('strong', null, 'Delete account'),
            createElement('p', null, 'This permanently removes your profile and cannot be undone.'),
          ),
          createElement('button', {
            type: 'button',
            className: 'danger-button',
            onClick: async () => {
              if (!window.confirm('Delete your account permanently?')) return;
              try {
                await deps.auth.deleteProfile();
                deps.store.setState((prev) => ({ ...prev, token: null, user: null }));
                deps.bus.emit('auth:logout', undefined);
                deps.bus.emit('notify', { type: 'success', message: 'Account deleted' });
                await deps.router.navigate('/', true);
              } catch {
                // API middleware reports request errors through the notification bus.
              }
            },
          }, 'Delete account'),
        ),
      );
      clearAndMount(target, form);
    };

    const initial = deps.store.getState().user;
    if (initial) render(initial);
    else void deps.auth.me().then((session) => {
      deps.store.setState((prev) => ({ ...prev, token: session.token, user: session.user }));
      render(session.user);
    }).catch(() => undefined);
  };
}
