import test from 'node:test';
import assert from 'node:assert/strict';
import { jsxDEV, Fragment } from '@lancen/web/jsx-dev-runtime';
import { jsx } from '@lancen/web/jsx-runtime';

test('development runtime resolves through public package exports', () => {
  const component = ({name}) => `Hello ${name}`;
  assert.equal(jsxDEV(component, {name:'LC'}, undefined, false, {fileName:'test.tsx',lineNumber:1}, undefined), jsx(component,{name:'LC'}));
  assert.deepEqual(jsxDEV(Fragment,{children:['a','b']},undefined,true),['a','b']);
});
