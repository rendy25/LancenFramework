import { jsx } from './jsx-runtime.js';
import type { Child } from './index.js';
export { Fragment, JSX } from './jsx-runtime.js';

// Automatic JSX transform in development mode passes debug metadata.
// LC does not need that metadata to render native DOM nodes.
export function jsxDEV(
  tag: string | ((props: any) => Child),
  props: Record<string, any>,
  _key?: string | number,
  _isStaticChildren?: boolean,
  _source?: { fileName?: string; lineNumber?: number; columnNumber?: number },
  _self?: unknown,
): Child {
  return jsx(tag, props);
}
