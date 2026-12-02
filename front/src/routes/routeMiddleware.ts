import type { RouteContext, GuardResult } from '../types/types';

export type RouteMiddleware = (
  context: RouteContext,
  next: () => Promise<GuardResult>,
) => Promise<GuardResult>; 

export function createRouteMiddlewarePipeline() {
  const stack: RouteMiddleware[] = [];

  const use = (...middleware: RouteMiddleware[]) => {
    stack.push(...middleware);
  };

  const run = (context: RouteContext, finalHandler: () => Promise<GuardResult> | GuardResult) => {
    const dispatch = (index: number): Promise<GuardResult> => {
      if (index === stack.length) return Promise.resolve(finalHandler());
      const current = stack[index];
      if (!current) return dispatch(index + 1);
      return Promise.resolve(current(context, () => dispatch(index + 1)));
    };
    return dispatch(0);
  };

  return { use, run, clear: () => stack.splice(0) };
}
