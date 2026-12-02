import type { ApiMiddleware } from '../api/api';

export const loggingMiddleware: ApiMiddleware = async (context, next) => {
  const startedAt = performance.now();
  try {
    return await next();
  } finally {
    const elapsed = Math.round(performance.now() - startedAt);
    console.debug(`[API] ${context.method} ${context.url} (${elapsed}ms)`);
  }
};
