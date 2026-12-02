import { createElement } from '../core/dom';
import type { AppEvents } from '../types/types';
import type { PubSub } from '../state/pubsub';

export function createNotify(bus: PubSub<AppEvents>) {
  const region = createElement('section', { className: 'toast-region', attrs: { 'aria-live': 'polite' } });
  const timers = new Set<number>();

  const unsubscribe = bus.on('notify', ({ message, type = 'info' }) => {
    const toast = createElement('div', { className: `toast toast-${type}`, role: 'status' },
      createElement('span', null, message),
      createElement('button', {
        className: 'toast-dismiss',
        type: 'button',
        attrs: { 'aria-label': 'Dismiss notification' },
        onClick: () => toast.remove(),
      }, '×'),
    );
    region.appendChild(toast);
    const timer = window.setTimeout(() => toast.remove(), 4000);
    timers.add(timer);
  });

  return {
    el: region,
    destroy: () => {
      unsubscribe();
      timers.forEach((timer) => window.clearTimeout(timer));
      timers.clear();
      region.remove();
    },
  };
}
