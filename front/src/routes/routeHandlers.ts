import type { RouteContext, GuardResult } from '../types/types';

export function createLogRouteMiddleware() {
  return async (context: RouteContext, next: () => Promise<GuardResult>): Promise<GuardResult> => {
    console.debug(`[ROUTE] ${context.path}`);
    return next();
  };
}
