import { createElement } from '../core/dom';

export function createLayout(authButton: HTMLElement) {
  const outlet = createElement('main', { id: 'app', className: 'route-outlet', attrs: { role: 'main' } });
  const nav = createElement('nav', { className: 'nav-links', attrs: { 'aria-label': 'Primary' } },
    createElement('a', { 'data-link': '', href: '/', className: 'nav-link' }, 'Home'),
    createElement('a', { 'data-link': '', href: '/chat/general', className: 'nav-link' }, 'General Chat'),
    createElement('a', { 'data-link': '', href: '/profile', className: 'nav-link' }, 'Profile'),
    createElement('a', { 'data-link': '', href: '/marketplace', className: 'nav-link' }, 'Marketplace'),
    createElement('a', { 'data-link': '', href: '/events', className: 'nav-link' }, 'Events'),
    createElement('a', { 'data-link': '', href: '/purchases', className: 'nav-link' }, 'Purchases'),
  );
  const header = createElement('header', { className: 'site-header' },
    createElement('a', { href: '/', 'data-link': '', className: 'brand' }, 'Local LLM'),
    nav,
    authButton,
  );
  const root = createElement('div', { className: 'app-shell' }, header, outlet);

  return {
    root,
    outlet,
    destroy: () => root.remove(),
  };
}
