import { clearAndMount, createElement } from '../../core/dom';
import type { MarketplaceService, EventListing } from '../../services/marketplace';

export function createMount(service: MarketplaceService) {
  return async (target: HTMLElement): Promise<() => void> => {
    clearAndMount(target, createElement('section', { className: 'marketplace-page' },
      createElement('h1', null, 'Events'),
      createElement('p', null, 'Loading…'),
    ));

    let disposed = false;
    const render = async (events: EventListing[]) => {
      if (disposed) return;
      const cards = [];
      for (const event of events) {
        const ticketResult = await service.tickets(event.id).catch(() => ({ items: [] }));
        cards.push(createElement('article', { className: 'market-card' },
          createElement('div', { className: 'market-card-body' },
            createElement('p', { className: 'eyebrow' }, new Date(event.startsAt).toLocaleString()),
            createElement('h2', null, event.title),
            createElement('p', null, `${event.venue} — ${event.description}`),
            createElement('div', { className: 'ticket-list' },
              ...ticketResult.items.map((ticket) => createElement('div', { className: 'ticket-row' },
                createElement('span', null, ticket.name),
                createElement('strong', null, `$${(ticket.priceCents / 100).toFixed(2)} · ${ticket.inventory} left`),
                createElement('button', { className: 'primary-button', type: 'button', attrs: { 'data-buy-ticket': ticket.id } }, 'Buy ticket'),
              )),
            ),
          ),
        ));
      }

      clearAndMount(target, createElement('section', { className: 'marketplace-page' },
        createElement('header', { className: 'page-header' },
          createElement('div', null,
            createElement('p', { className: 'eyebrow' }, 'Discover'),
            createElement('h1', null, 'Events'),
          ),
        ),
        createElement('div', { className: 'card-grid' }, ...cards),
      ));

      target.querySelectorAll('[data-buy-ticket]').forEach((button) => {
        button.addEventListener('click', () => {
          const id = (button as HTMLElement).dataset.buyTicket;
          if (!id) return;
          void service.checkout({ itemType: 'ticket', itemId: id, quantity: 1 }).then((result) => {
            window.location.href = result.url;
          });
        });
      });
    };

    try {
      const result = await service.events();
      await render(result.items);
    } catch {
      clearAndMount(target, createElement('section', { className: 'empty-state' },
        createElement('h1', null, 'Unable to load events'),
      ));
    }

    const socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/live`);
    socket.onmessage = () => { void service.events().then((result) => render(result.items)); };
    return () => { disposed = true; socket.close(); };
  };
}
