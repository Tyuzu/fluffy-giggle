import { createElement, clearAndMount } from '../../core/dom';
import type { RouteContext } from '../../types/types';

export function mount(target: HTMLElement, _ctx: RouteContext): void {
  clearAndMount(target, createElement('section', { className: 'hero' },
    createElement('p', { className: 'eyebrow' }, 'Local chat workspace'),
    createElement('h1', null, 'A clean shell for local conversations'),
    createElement('p', { className: 'hero-copy' }, 'Explore the rooms, authenticate, and keep the route state in sync.'),
    createElement('div', { className: 'hero-actions' },
      createElement('a', { href: '/chat/general', 'data-link': '', className: 'primary-button' }, 'Open General Chat'),
      createElement('a', { href: '/login', 'data-link': '', className: 'secondary-button' }, 'Login'),
      createElement('a', { href: '/signup', 'data-link': '', className: 'secondary-button' }, 'Sign Up'),
    ),
  ));
}
