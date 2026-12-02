export type Middleware<TContext> = (
  context: TContext,
  next: () => Promise<unknown>,
) => Promise<unknown>;

export function createMiddlewarePipeline<TContext>() {
  const stack: Middleware<TContext>[] = [];

  const use = (...middleware: Middleware<TContext>[]) => {
    stack.push(...middleware);
  };

  const run = (context: TContext, finalHandler: () => Promise<unknown>) => {
    const dispatch = (index: number): Promise<unknown> => {
      if (index === stack.length) return finalHandler();
      const current = stack[index];
      if (!current) return dispatch(index + 1);
      return current(context, () => dispatch(index + 1));
    };
    return dispatch(0);
  };

  return { use, run, clear: () => stack.splice(0) };
}
