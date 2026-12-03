import { clearAndMount, createElement } from '../../core/dom';
import type { MarketplaceService } from '../../services/marketplace';

function field(labelText: string, name: string, type = 'text', value = ''): HTMLLabelElement {
  const input = createElement('input', { name, type, value, required: true }) as HTMLInputElement;
  return createElement('label', { className: 'field' }, labelText, input);
}

export function createMount(service: MarketplaceService) {
  return async (target: HTMLElement): Promise<() => void> => {
    let disposed = false;

    const load = async () => {
      const result = await service.events();
      if (disposed) return;

      const eventCards = [] as HTMLElement[];
      for (const event of result.items) {
        const ticketResult = await service.tickets(event.id).catch(() => ({ items: [] }));
        const merchandiseResult = await service.eventMerchandise(event.id).catch(() => ({ items: [] }));

        const ticketName = field('Ticket name', 'name');
        const ticketPrice = field('Price (USD)', 'price', 'number');
        const ticketInventory = field('Quantity', 'inventory', 'number');
        ticketPrice.querySelector('input')?.setAttribute('min', '0');
        ticketInventory.querySelector('input')?.setAttribute('min', '0');

        const merchName = field('Merchandise name', 'name');
        const merchPrice = field('Price (USD)', 'price', 'number');
        const merchInventory = field('Quantity', 'inventory', 'number');
        merchPrice.querySelector('input')?.setAttribute('min', '0');
        merchInventory.querySelector('input')?.setAttribute('min', '0');

        const ticketForm = createElement('form', { className: 'inline-form', attrs: { 'data-ticket-form': event.id } },
          ticketName, ticketPrice, ticketInventory,
          createElement('button', { className: 'secondary-button', type: 'submit' }, 'Add ticket'),
        ) as HTMLFormElement;

        const merchForm = createElement('form', { className: 'inline-form', attrs: { 'data-merch-form': event.id } },
          merchName, merchPrice, merchInventory,
          createElement('button', { className: 'secondary-button', type: 'submit' }, 'Add merchandise'),
        ) as HTMLFormElement;

        ticketForm.addEventListener('submit', (submitEvent) => {
          submitEvent.preventDefault();
          const name = (ticketForm.querySelector('[name="name"]') as HTMLInputElement).value;
          const price = Number((ticketForm.querySelector('[name="price"]') as HTMLInputElement).value);
          const inventory = Number((ticketForm.querySelector('[name="inventory"]') as HTMLInputElement).value);
          void service.createTicket(event.id, { name, priceCents: Math.round(price * 100), inventory, currency: 'usd' }).then(() => load());
        });

        merchForm.addEventListener('submit', (submitEvent) => {
          submitEvent.preventDefault();
          const name = (merchForm.querySelector('[name="name"]') as HTMLInputElement).value;
          const price = Number((merchForm.querySelector('[name="price"]') as HTMLInputElement).value);
          const inventory = Number((merchForm.querySelector('[name="inventory"]') as HTMLInputElement).value);
          void service.createMerchandise({ entityType: 'event', entityId: event.id, name, description: `Merchandise for ${event.title}`, priceCents: Math.round(price * 100), inventory, currency: 'usd', imageUrl: '' }).then(() => load());
        });

        eventCards.push(createElement('article', { className: 'market-card' },
          createElement('div', { className: 'market-card-body' },
            createElement('p', { className: 'eyebrow' }, new Date(event.startsAt).toLocaleString()),
            createElement('h2', null, event.title),
            createElement('p', null, `${event.venue} — ${event.description}`),
            createElement('h3', null, 'Tickets'),
            createElement('div', { className: 'ticket-list' },
              ...ticketResult.items.map((ticket) => createElement('div', { className: 'ticket-row' },
                createElement('span', null, ticket.name),
                createElement('strong', null, `$${(ticket.priceCents / 100).toFixed(2)} · ${ticket.inventory} left`),
                createElement('button', { className: 'primary-button', type: 'button', attrs: { 'data-buy-ticket': ticket.id } }, 'Buy ticket'),
              )),
              ticketForm,
            ),
            createElement('h3', null, 'Event merchandise'),
            createElement('div', { className: 'ticket-list' },
              ...merchandiseResult.items.map((item) => createElement('div', { className: 'ticket-row' },
                createElement('span', null, item.name),
                createElement('strong', null, `$${(item.priceCents / 100).toFixed(2)} · ${item.inventory} left`),
                createElement('button', { className: 'primary-button', type: 'button', attrs: { 'data-buy-merchandise': item.id } }, 'Buy'),
              )),
              merchForm,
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
          createElement('button', { className: 'primary-button', type: 'button', attrs: { 'data-create-event': '' } }, 'Create event'),
        ),
        createElement('div', { className: 'card-grid' }, ...eventCards),
      ));

      const createButton = target.querySelector('[data-create-event]');
      createButton?.addEventListener('click', () => showEventForm(target, service, load));

      target.querySelectorAll('[data-buy-ticket]').forEach((button) => {
        button.addEventListener('click', () => {
          const id = (button as HTMLElement).dataset.buyTicket;
          if (id) void service.checkout({ itemType: 'ticket', itemId: id, quantity: 1 }).then((result) => { window.location.href = result.url; });
        });
      });
      target.querySelectorAll('[data-buy-merchandise]').forEach((button) => {
        button.addEventListener('click', () => {
          const id = (button as HTMLElement).dataset.buyMerchandise;
          if (id) void service.checkout({ itemType: 'merchandise', itemId: id, quantity: 1 }).then((result) => { window.location.href = result.url; });
        });
      });
    };

    await load();
    const socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/live`);
    socket.onmessage = () => { void load(); };
    return () => { disposed = true; socket.close(); };
  };
}

function showEventForm(target: HTMLElement, service: MarketplaceService, reload: () => Promise<void>): void {
  const title = field('Event title', 'title');
  const venue = field('Venue', 'venue');
  const startsAt = field('Start date and time', 'startsAt', 'datetime-local');
  const description = field('Description', 'description');
  const form = createElement('form', { className: 'login-card event-form' },
    createElement('p', { className: 'eyebrow' }, 'Create event'),
    title, venue, startsAt, description,
    createElement('button', { className: 'primary-button', type: 'submit' }, 'Create event'),
  ) as HTMLFormElement;

  form.addEventListener('submit', (event) => {
    event.preventDefault();
    const value = (name: string) => (form.querySelector(`[name="${name}"]`) as HTMLInputElement).value;
    void service.createEvent({
      title: value('title'), venue: value('venue'), startsAt: new Date(value('startsAt')).toISOString(),
      description: value('description'), imageUrl: '',
    }).then(() => reload());
  });
  clearAndMount(target, createElement('section', { className: 'marketplace-page' }, form));
}
