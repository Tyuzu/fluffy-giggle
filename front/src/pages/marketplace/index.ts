import { clearAndMount, createElement } from '../../core/dom';
import type { MarketplaceService, Merchandise } from '../../services/marketplace';

export function createMount(service: MarketplaceService) {
  return async (target: HTMLElement): Promise<() => void> => {
    clearAndMount(target, createElement('section', { className: 'marketplace-page' },
      createElement('h1', null, 'Merchandise'),
      createElement('p', null, 'Loading…'),
    ));

    let disposed = false;
    const render = (items: Merchandise[]) => {
      if (disposed) return;
      clearAndMount(target, createElement('section', { className: 'marketplace-page' },
        createElement('header', { className: 'page-header' },
          createElement('div', null,
            createElement('p', { className: 'eyebrow' }, 'Shop'),
            createElement('h1', null, 'Merchandise'),
          ),
        ),
        createElement('div', { className: 'card-grid' },
          ...items.map((item) => createElement('article', { className: 'market-card' },
            createElement('div', { className: 'market-card-cover' },
              item.imageUrl
                ? createElement('img', { src: item.imageUrl, alt: item.name })
                : createElement('span', null, '★'),
            ),
            createElement('div', { className: 'market-card-body' },
              createElement('p', { className: 'eyebrow' }, `${item.inventory} in stock`),
              createElement('h2', null, item.name),
              createElement('p', null, item.description),
              createElement('div', { className: 'market-card-actions' },
                createElement('strong', null, `$${(item.priceCents / 100).toFixed(2)}`),
                createElement('button', { className: 'primary-button', type: 'button', attrs: { 'data-buy-merchandise': item.id } }, 'Buy'),
              ),
            ),
          )),
        ),
      ));

      target.querySelectorAll('[data-buy-merchandise]').forEach((button) => {
        button.addEventListener('click', () => {
          const id = (button as HTMLElement).dataset.buyMerchandise;
          if (!id) return;
          void service.checkout({ itemType: 'merchandise', itemId: id, quantity: 1 }).then((result) => {
            window.location.href = result.url;
          });
        });
      });
    };

    try {
      const result = await service.merchandise();
      render(result.items);
    } catch {
      clearAndMount(target, createElement('section', { className: 'empty-state' },
        createElement('h1', null, 'Unable to load merchandise'),
      ));
    }

    const socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/live`);
    socket.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data) as { event?: string };
        if (message.event?.startsWith('merchandise.') || message.event?.startsWith('purchase.')) {
          void service.merchandise().then((result) => render(result.items));
        }
      } catch {}
    };

    return () => { disposed = true; socket.close(); };
  };
}
