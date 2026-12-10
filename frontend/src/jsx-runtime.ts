import { h, type Child } from './index.js';
export function jsx(tag:string|((props:any)=>Child),props:Record<string,any>){return h(tag,props);}
export const jsxs=jsx;
export function Fragment(props:{children:Child}):Child{return props.children;}
export namespace JSX { export type Element=Child; export interface IntrinsicElements {[tag:string]:Record<string,any>} }
