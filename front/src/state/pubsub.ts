export type PubSub<Events extends Record<string, unknown>> = {
  on<K extends keyof Events>(event: K, handler: (payload: Events[K]) => void): () => void;
  emit<K extends keyof Events>(event: K, payload: Events[K]): void;
  clear(): void;
};

export function createPubSub<Events extends Record<string, unknown>>(): PubSub<Events> {
  const listeners = new Map<keyof Events, Set<(payload: never) => void>>();

  const on = <K extends keyof Events>(event: K, handler: (payload: Events[K]) => void) => {
    let set = listeners.get(event) as Set<(payload: never) => void> | undefined;
    if (!set) {
      set = new Set();
      listeners.set(event, set);
    }
    const typedHandler = handler as (payload: never) => void;
    set.add(typedHandler);
    return () => set?.delete(typedHandler);
  };

  const emit = <K extends keyof Events>(event: K, payload: Events[K]) => {
    const set = listeners.get(event) as Set<(payload: Events[K]) => void> | undefined;
    set?.forEach((handler) => handler(payload));
  };

  return { on, emit, clear: () => listeners.clear() };
}
