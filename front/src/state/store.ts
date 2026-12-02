export type Store<T extends Record<string, unknown>> = {
  getState(): T;
  setState(updater: (prev: T) => T): void;
  subscribe(listener: (next: T, prev: T) => void): () => void;
  select<S>(selector: (state: T) => S, onChange: (next: S, prev: S) => void): () => void;
};

export function createStore<T extends Record<string, unknown>>(
  initialState: T,
  options: { key?: string; version?: number } = {},
): Store<T> {
  let state = initialState;

  if (options.key) {
    try {
      const raw = localStorage.getItem(options.key);
      if (raw) {
        const parsed = JSON.parse(raw) as { version: number; state: T };
        if (parsed.version === options.version) state = { ...initialState, ...parsed.state };
      }
    } catch {
      state = initialState;
    }
  }

  const listeners = new Set<(next: T, prev: T) => void>();
  const persist = (value: T) => {
    if (!options.key) return;
    try {
      localStorage.setItem(options.key, JSON.stringify({ version: options.version, state: value }));
    } catch {
      // Storage can be unavailable or full.
    }
  };

  const setState = (updater: (prev: T) => T) => {
    const prev = state;
    const next = updater(prev);
    if (Object.is(next, prev)) return;
    state = next;
    persist(next);
    listeners.forEach((listener) => listener(next, prev));
  };

  const subscribe = (listener: (next: T, prev: T) => void) => {
    listeners.add(listener);
    return () => { listeners.delete(listener); };
  };

  const select = <S>(selector: (state: T) => S, onChange: (next: S, prev: S) => void) => {
    let previous = selector(state);
    return subscribe((next) => {
      const selected = selector(next);
      if (!Object.is(selected, previous)) {
        const before = previous;
        previous = selected;
        onChange(selected, before);
      }
    });
  };

  return { getState: () => state, setState, subscribe, select };
}
