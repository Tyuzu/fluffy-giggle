import { clearAndMount, createElement } from '../../core/dom';
import type { MarketplaceService } from '../../services/marketplace';

export function createMount(service: MarketplaceService) {
  return async (target: HTMLElement): Promise<() => void> => {
    clearAndMount(target, createElement('section', { className: 'marketplace-page' },
      createElement('h1', null, 'Purchases'),
      createElement('p', null, 'Loading…'),
    ));

    try {
      const result = await service.purchases();
      const params = new URLSearchParams(location.search);
      const checkoutState = params.get('checkout');
      const checkoutNotice = checkoutState === 'success'
        ? createElement('p', { className: 'checkout-notice checkout-success' }, 'Payment completed. Your purchase will be updated shortly.')
        : checkoutState === 'cancelled'
          ? createElement('p', { className: 'checkout-notice checkout-cancelled' }, 'Checkout cancelled. No purchase was completed.')
          : null;
      clearAndMount(target, createElement('section', { className: 'marketplace-page' },
        createElement('header', { className: 'page-header' },
          createElement('div', null,
            createElement('p', { className: 'eyebrow' }, 'Account'),
            createElement('h1', null, 'Purchases'),
            ...(checkoutNotice ? [checkoutNotice] : []),
          ),
        ),
        createElement('div', { className: 'purchase-list' },
          ...result.items.map((purchase) => createElement('article', { className: 'purchase-row' },
            createElement('div', null,
              createElement('strong', null, purchase.itemType === 'ticket'
                ? `Ticket · ${purchase.itemId}`
                : `Merchandise · ${purchase.itemId}`),
              createElement('p', null, `Quantity: ${purchase.quantity}`),
            ),
            createElement('div', { className: 'purchase-status' },
              createElement('strong', null, `$${(purchase.amountCents / 100).toFixed(2)}`),
              createElement('span', { className: `status status-${purchase.status}` }, purchase.status),
            ),
          )),
        ),
      ));
    } catch {
      clearAndMount(target, createElement('section', { className: 'empty-state' },
        createElement('h1', null, 'Unable to load purchases'),
      ));
    }

    const socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/live`);
    socket.onmessage = () => { void service.purchases().then((result) => {
      // Re-rendered by a route reload or subsequent navigation.
      void result;
    }); };
    return () => socket.close();
  };
}
