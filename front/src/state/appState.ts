import type { AppState } from '../types/types';
import { createStore } from './store';

export function createAppStore() {
  return createStore<AppState>(
    { token: null, user: null },
    { key: 'local-llm-app', version: 1 },
  );
}
