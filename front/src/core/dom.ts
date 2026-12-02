type ElementProps = Record<string, unknown> & {
  className?: string;
  class?: string;
  style?: string | Partial<CSSStyleDeclaration>;
  dataset?: Record<string, string>;
  attrs?: Record<string, string | number | boolean | null | undefined>;
};

type SvgTag = 'svg' | 'path' | 'circle' | 'rect' | 'line' | 'polygon' | 'polyline' | 'g';

function appendChildren(parent: Node, children: unknown[]): void {
  for (const child of children.flat(Infinity)) {
    if (child === null || child === undefined || child === false || child === true) continue;
    if (child instanceof Node) parent.appendChild(child);
    else parent.appendChild(document.createTextNode(String(child)));
  }
}

export function createElement<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  props?: ElementProps | null,
  ...children: unknown[]
): HTMLElementTagNameMap[K];
export function createElement<K extends SvgTag>(
  tag: K,
  props?: ElementProps | null,
  ...children: unknown[]
): SVGElement;
export function createElement(tag: string, props: ElementProps | null = {}, ...children: unknown[]): HTMLElement | SVGElement {
  const svgTags = new Set(['svg', 'path', 'circle', 'rect', 'line', 'polygon', 'polyline', 'g']);
  const element = svgTags.has(tag)
    ? document.createElementNS('http://www.w3.org/2000/svg', tag)
    : document.createElement(tag);

  for (const [key, value] of Object.entries(props ?? {})) {
    if (value == null) continue;
    if (key === 'class' || key === 'className') {
      element.setAttribute('class', String(value));
    } else if (key === 'style') {
      if (typeof value === 'string') element.setAttribute('style', value);
      else Object.assign((element as HTMLElement).style, value);
    } else if (key === 'dataset') {
      for (const [name, dataValue] of Object.entries(value as Record<string, string>)) {
        element.setAttribute(`data-${name}`, dataValue);
      }
    } else if (key === 'attrs') {
      for (const [name, attrValue] of Object.entries(value as Record<string, string | number | boolean | null | undefined>)) {
        if (attrValue === null || attrValue === undefined) continue;
        if (typeof attrValue === 'boolean') {
          if (attrValue) element.setAttribute(name, '');
        } else element.setAttribute(name, String(attrValue));
      }
    } else if (key.startsWith('on') && typeof value === 'function') {
      const eventName = key.slice(2).toLowerCase();
      element.addEventListener(eventName, value as EventListener);
    } else if (key in element) {
      try { (element as unknown as Record<string, unknown>)[key] = value; } catch { element.setAttribute(key, String(value)); }
    } else if (typeof value === 'boolean') {
      if (value) element.setAttribute(key, '');
    } else {
      element.setAttribute(key, String(value));
    }
  }

  appendChildren(element, children);
  return element;
}

export function clearAndMount(container: Element, node: Node): void {
  container.replaceChildren(node);
}

export function mountMany(container: Element, nodes: Node[]): void {
  container.replaceChildren(...nodes);
}
