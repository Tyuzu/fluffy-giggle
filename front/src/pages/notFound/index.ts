import { createElement, clearAndMount } from '../../core/dom';
import type { RouteContext } from '../../types/types';

export function mount(target: HTMLElement, _ctx: RouteContext): void {
  clearAndMount(target, createElement('section', { className: 'empty-state' },
    createElement('span', { className: 'empty-code' }, '404'),
    createElement('h1', null, 'Route not found'),
    createElement('a', { href: '/', 'data-link': '', className: 'secondary-button' }, 'Back home'),
  ));
}
