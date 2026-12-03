import { clearAndMount, createElement } from '../../core/dom';
import type { MarketplaceService, Merchandise } from '../../services/marketplace';

function formField(labelText: string, name: string, type = 'text', value = ''): HTMLLabelElement {
  const input = createElement('input', { name, type, value, required: type !== 'text' || name !== 'imageUrl' }) as HTMLInputElement;
  return createElement('label', { className: 'field' }, labelText, input);
}

export function createMount(service: MarketplaceService) {
  return async (target: HTMLElement): Promise<() => void> => {
    clearAndMount(target, createElement('section', { className: 'marketplace-page' },
      createElement('h1', null, 'Merchandise'),
      createElement('p', null, 'Loading…'),
    ));

    let disposed = false;
    const render = (items: Merchandise[]) => {
      if (disposed) return;

      const name = formField('Name', 'name');
      const description = formField('Description', 'description');
      const price = formField('Price (USD)', 'price', 'number');
      const inventory = formField('Inventory', 'inventory', 'number');
      const imageUrl = formField('Image URL (optional)', 'imageUrl');
      (price.querySelector('input') as HTMLInputElement).min = '0.50';
      (price.querySelector('input') as HTMLInputElement).step = '0.01';
      (inventory.querySelector('input') as HTMLInputElement).min = '0';

      const sellForm = createElement('form', { className: 'sell-form' },
        createElement('p', { className: 'eyebrow' }, 'Sell on the marketplace'),
        createElement('div', { className: 'sell-form-grid' }, name, description, price, inventory, imageUrl),
        createElement('button', { className: 'secondary-button', type: 'submit' }, 'Create listing'),
      ) as HTMLFormElement;

      sellForm.addEventListener('submit', (event) => {
        event.preventDefault();
        const value = (fieldName: string) => (sellForm.querySelector(`[name="${fieldName}"]`) as HTMLInputElement).value;
        const priceValue = Number(value('price'));
        const inventoryValue = Number(value('inventory'));
        if (!Number.isFinite(priceValue) || priceValue < 0.5 || !Number.isInteger(inventoryValue) || inventoryValue < 0) return;
        void service.createMerchandise({
          entityType: 'standalone', name: value('name'), description: value('description'),
          priceCents: Math.round(priceValue * 100), inventory: inventoryValue, currency: 'usd', imageUrl: value('imageUrl'),
        }).then(() => service.merchandise()).then((result) => render(result.items));
      });

      clearAndMount(target, createElement('section', { className: 'marketplace-page' },
        createElement('header', { className: 'page-header' },
          createElement('div', null,
            createElement('p', { className: 'eyebrow' }, 'Shop'),
            createElement('h1', null, 'Merchandise'),
          ),
        ),
        sellForm,
        createElement('div', { className: 'card-grid' },
          ...items.map((item) => {
            const quantity = createElement('input', { type: 'number', value: '1', min: '1', max: String(item.inventory), className: 'quantity-input', attrs: { 'aria-label': `Quantity for ${item.name}` } }) as HTMLInputElement;
            const buyButton = createElement('button', {
              className: 'primary-button', type: 'button', disabled: item.inventory < 1,
            }, item.inventory < 1 ? 'Sold out' : 'Buy') as HTMLButtonElement;
            buyButton.addEventListener('click', () => {
              const requested = Number(quantity.value);
              if (!Number.isInteger(requested) || requested < 1 || requested > item.inventory) {
                buyButton.textContent = 'Invalid quantity';
                return;
              }
              buyButton.disabled = true;
              buyButton.textContent = 'Redirecting…';
              void service.checkout({ itemType: 'merchandise', itemId: item.id, quantity: requested })
                .then((result) => { window.location.href = result.url; })
                .catch(() => { buyButton.disabled = false; buyButton.textContent = 'Try again'; });
            });
            return createElement('article', { className: 'market-card' },
              createElement('div', { className: 'market-card-cover' },
                item.imageUrl ? createElement('img', { src: item.imageUrl, alt: item.name }) : createElement('span', null, '★'),
              ),
              createElement('div', { className: 'market-card-body' },
                createElement('p', { className: 'eyebrow' }, `${item.inventory} in stock`),
                createElement('h2', null, item.name),
                createElement('p', null, item.description),
                createElement('div', { className: 'market-card-actions' },
                  createElement('strong', null, `$${(item.priceCents / 100).toFixed(2)}`),
                  createElement('div', { className: 'buy-controls' }, quantity, buyButton),
                ),
              ),
            );
          }),
        ),
      ));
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
