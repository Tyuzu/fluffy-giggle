import type { ApiClient } from '../../api/api';

export type Merchandise = {
  id: string;
  sellerId: string;
  eventId?: string;
  name: string;
  description: string;
  priceCents: number;
  currency: string;
  inventory: number;
  imageUrl: string;
  status: string;
  entityType: string;
  entityId?: string;
};

export type EventListing = {
  id: string;
  organizerId: string;
  title: string;
  description: string;
  venue: string;
  startsAt: string;
  imageUrl: string;
  status: string;
};

export type TicketType = {
  id: string;
  eventId: string;
  name: string;
  priceCents: number;
  currency: string;
  inventory: number;
  status: string;
};

export type Purchase = {
  id: string;
  buyerId: string;
  itemType: 'merchandise' | 'ticket';
  itemId: string;
  quantity: number;
  amountCents: number;
  currency: string;
  status: string;
  stripeSessionId: string;
};

export type MarketplaceService = {
  merchandise: () => Promise<{ items: Merchandise[] }>;
  eventMerchandise: (eventId: string) => Promise<{ items: Merchandise[] }>;
  createMerchandise: (body: { entityType?: string; entityId?: string; name: string; description: string; priceCents: number; inventory: number; currency: string; imageUrl: string }) => Promise<{ item: Merchandise }>;
  updateMerchandise: (id: string, body: { name: string; description: string; priceCents: number; inventory: number; currency: string; imageUrl: string }) => Promise<{ item: Merchandise }>;
  deleteMerchandise: (id: string) => Promise<{ deleted: boolean }>;
  events: () => Promise<{ items: EventListing[] }>;
  createEvent: (body: { title: string; description: string; venue: string; startsAt: string; imageUrl: string }) => Promise<{ item: EventListing }>;
  updateEvent: (id: string, body: { title: string; description: string; venue: string; startsAt: string; imageUrl: string }) => Promise<{ item: EventListing }>;
  deleteEvent: (id: string) => Promise<{ deleted: boolean }>;
  tickets: (eventId: string) => Promise<{ items: TicketType[] }>;
  createTicket: (eventId: string, body: { name: string; priceCents: number; inventory: number; currency: string }) => Promise<{ item: TicketType }>;
  checkout: (body: { itemType: 'merchandise' | 'ticket'; itemId: string; quantity: number }) => Promise<{ url: string; id: string }>;
  purchases: () => Promise<{ items: Purchase[] }>;
};

export function createMarketplaceService(api: ApiClient): MarketplaceService {
  return {
    merchandise: () => api.get('/marketplace/merchandise'),
    eventMerchandise: (eventId) => api.get(`/events/${encodeURIComponent(eventId)}/merchandise`),
    createMerchandise: (body) => body.entityType === 'event' && body.entityId
      ? api.post(`/events/${encodeURIComponent(body.entityId)}/merchandise`, body)
      : api.post('/marketplace/merchandise', body),
    updateMerchandise: (id, body) => api.patch(`/marketplace/merchandise/${encodeURIComponent(id)}`, body),
    deleteMerchandise: (id) => api.delete(`/marketplace/merchandise/${encodeURIComponent(id)}`),
    events: () => api.get('/events'),
    createEvent: (body) => api.post('/events', body),
    updateEvent: (id, body) => api.patch(`/events/${encodeURIComponent(id)}`, body),
    deleteEvent: (id) => api.delete(`/events/${encodeURIComponent(id)}`),
    tickets: (eventId) => api.get(`/events/${encodeURIComponent(eventId)}/tickets`),
    createTicket: (eventId, body) => api.post(`/events/${encodeURIComponent(eventId)}/tickets`, body),
    checkout: (body) => api.post('/checkout', body),
    purchases: () => api.get('/purchases'),
  };
}
