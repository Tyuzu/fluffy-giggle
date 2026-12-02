import { clearAndMount, createElement } from '../../core/dom';
import type { Router } from '../../routes/router';
import type { AuthService } from '../../services/auth';
import type { RouteContext } from '../../types/types';

export type PublicProfileDeps = {
  auth: AuthService;
  router: Router;
};

export function createMount(deps: PublicProfileDeps) {
  return (target: HTMLElement, ctx: RouteContext): void => {
    const username = ctx.params.username;
    if (!username) {
      clearAndMount(target, createElement('section', { className: 'empty-state' },
        createElement('h1', null, 'Profile unavailable'),
        createElement('a', { 'data-link': '', href: '/', className: 'secondary-button' }, 'Back home'),
      ));
      return;
    }

    clearAndMount(target, createElement('section', { className: 'empty-state' },
      createElement('p', { className: 'eyebrow' }, 'Loading'),
      createElement('h1', null, 'Profile'),
    ));

    void deps.auth.getPublicProfile(username).then(({ user }) => {
      clearAndMount(target, createElement('section', { className: 'profile-card' },
        createElement('div', null,
          createElement('p', { className: 'eyebrow' }, 'User profile'),
          createElement('h1', null, user.username),
        ),
        createElement('p', { className: 'form-footer' }, `User ID: ${user.id}`),
        createElement('a', {
          'data-link': '',
          href: '/',
          className: 'secondary-button',
        }, 'Back home'),
      ));
    }).catch(() => {
      clearAndMount(target, createElement('section', { className: 'empty-state' },
        createElement('p', { className: 'eyebrow' }, 'Not found'),
        createElement('h1', null, 'Profile unavailable'),
        createElement('a', { 'data-link': '', href: '/', className: 'secondary-button' }, 'Back home'),
      ));
    });
  };
}
