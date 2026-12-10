type Cleanup = () => void;
type Observer = { run: () => void; deps: Set<Set<Observer>>; stopped: boolean };
let active: Observer | undefined;
let depth = 0;
const pending = new Set<Observer>();
function detach(o: Observer) { for (const d of o.deps) d.delete(o); o.deps.clear(); }
function schedule(o: Observer) { if (o.stopped) return; if (depth) pending.add(o); else o.run(); }
export function rx<T>(initial: T) {
  let value = initial; const deps = new Set<Observer>();
  return { get value(): T { if (active && !active.stopped) { deps.add(active); active.deps.add(deps); } return value; }, set value(next: T) { if (Object.is(value,next)) return; value=next; for(const o of [...deps]) schedule(o); } };
}
export function effect(fn: () => void): Cleanup {
  let running = false;
  const o: Observer = {deps:new Set(),stopped:false,run(){if(o.stopped||running)return;detach(o);const prev=active;active=o;running=true;try{fn();}finally{active=prev;running=false;}}};
  try{o.run();}catch(e){detach(o);o.stopped=true;throw e;}
  return ()=>{o.stopped=true;pending.delete(o);detach(o);};
}
export function batch(fn:()=>void){depth++;try{fn();}finally{if(--depth===0){const observers=[...pending];pending.clear();for(const o of observers)o.run();}}}
export function computed<T>(fn:()=>T){return {get value(){return fn();}};}
export function watch<T>(source:()=>T, callback:(value:T,old:T)=>void):Cleanup{let first=true;let previous:T;return effect(()=>{const v=source();if(!first&&!Object.is(v,previous)){const p=active;active=undefined;try{callback(v,previous);}finally{active=p;}}previous=v;first=false;});}
export abstract class Controller {
  private cleanups: Cleanup[] = [];
  private disposed = false;
  onInit() {} onReady() {} onClose() {}
  own(cleanup: Cleanup) { if (this.disposed) cleanup(); else this.cleanups.push(cleanup); return cleanup; }
  dispose() {
    if (this.disposed) return;
    this.disposed = true;
    const errors: unknown[] = [];
    for (const f of this.cleanups.splice(0).reverse()) { try { f(); } catch(e) { errors.push(e); } }
    try { this.onClose(); } catch(e) { errors.push(e); }
    if (errors.length) throw new AggregateError(errors, 'LC controller cleanup failed');
  }
}
export abstract class Model {}
export abstract class Binding { abstract dependencies(): void; }
type Constructor<T> = new (...args:any[]) => T;
type Entry = {factory:()=>any; value?:any; state:'new'|'initializing'|'ready'|'failed'; error?:unknown};
class Container {
  constructor(private parent?:Container) {}
  private entries = new Map<Constructor<any>,Entry>();
  private order: Controller[] = [];
  private closed = false;
  lazyPut<T>(key:Constructor<T>,factory:()=>T) {
    if(this.closed) throw new Error('LC container closed');
    if(this.entries.has(key)) throw new Error('Duplicate LC dependency');
    this.entries.set(key,{factory,state:'new'});
  }
  put<T>(key:Constructor<T>,value:T) { this.lazyPut(key,()=>value); return this.find(key); }
  find<T>(key:Constructor<T>):T {
    if(this.closed) throw new Error('LC container closed');
    const e=this.entries.get(key);
    if(!e) { if(this.parent) return this.parent.find(key); throw new Error('LC dependency not found'); }
    if(e.state==='initializing') throw new Error('Circular LC dependency: '+key.name);
    if(e.state==='failed') throw e.error;
    if(e.state==='new') {
      e.state='initializing';
      try {
        e.value=e.factory();
        if(e.value instanceof Controller) { e.value.onInit(); e.value.onReady(); this.order.push(e.value); }
        e.state='ready';
      } catch(err) {
        e.state='failed'; e.error=err;
        if(e.value instanceof Controller) { try { e.value.dispose(); } catch(cleanup) { console.error(cleanup); } }
        throw err;
      }
    }
    return e.value;
  }
  close() {
    if(this.closed) return;
    this.closed=true;
    const errors:unknown[]=[];
    for(const v of this.order.splice(0).reverse()) { try { v.dispose(); } catch(e) { errors.push(e); } }
    this.entries.clear();
    if(errors.length) throw new AggregateError(errors,'LC container cleanup failed');
  }
}
let container=new Container();
export abstract class View<T extends Controller>{constructor(public readonly controller:T){}abstract build():Child;}
export type Child=Node|string|number|boolean|null|undefined|Child[];
const nodeCleanups=new WeakMap<Node,Cleanup[]>();
function ownNode(n:Node,f:Cleanup){nodeCleanups.set(n,[...(nodeCleanups.get(n)||[]),f]);}
export function disposeNode(n:Node){const errors:unknown[]=[];for(const c of Array.from(n.childNodes)){try{disposeNode(c)}catch(e){errors.push(e)}}const fs=nodeCleanups.get(n)||[];nodeCleanups.delete(n);for(const f of fs){try{f()}catch(e){errors.push(e)}}if(errors.length)throw new AggregateError(errors,'LC node cleanup failed');}
export function append(parent:Node,child:Child){if(Array.isArray(child)){for(const c of child)append(parent,c);}else if(child instanceof Node){parent.appendChild(child);}else if(child!==null&&child!==undefined&&typeof child!=='boolean'){parent.appendChild(document.createTextNode(String(child)));}}
export function h(tag:string|((props:any)=>Child),props:Record<string,any>|null,...children:Child[]):Child{const p=props||{};if(typeof tag==='function')return tag({...p,children:children.length?children:p.children});if(!/^[a-z][a-z0-9-]*$/i.test(tag)||['script','iframe','object','embed','base'].includes(tag.toLowerCase()))throw new Error('Unsupported tag');const node=document.createElement(tag);for(const [k,v] of Object.entries(p)){if(k==='children'||k==='key'||v==null||v===false)continue;if(k==='innerHTML'||k==='outerHTML'||k==='dangerouslySetInnerHTML'||k==='srcdoc')throw new Error('Unsafe markup property');if(/^on[A-Z]/.test(k)&&typeof v==='function'){const event=k.slice(2).toLowerCase();node.addEventListener(event,v);ownNode(node,()=>node.removeEventListener(event,v));continue;}if(/^on/i.test(k))throw new Error('Unsafe event attribute');if(['href','src','action','formaction','xlink:href'].includes(k.toLowerCase())){const url=new URL(String(v),document.baseURI);if(!['http:','https:','mailto:','tel:'].includes(url.protocol))throw new Error('Unsafe URL');}if(k==='className')node.className=String(v);else if(k==='value'&&'value' in node)(node as HTMLInputElement).value=String(v);else if(k==='checked'&&'checked' in node)(node as HTMLInputElement).checked=Boolean(v);else if(k==='style'&&typeof v==='object')Object.assign(node.style,v);else node.setAttribute(k,v===true?'':String(v));}append(node,children.length?children:p.children);return node;}
export function obx(render:()=>Child){const node=document.createElement('span');node.style.display='contents';const stop=effect(()=>{const next=render();for(const c of Array.from(node.childNodes))disposeNode(c);node.replaceChildren();append(node,next);});ownNode(node,stop);return node;}
export interface Page { name:string; binding?:Binding; view:()=>View<any>|Child; guard?:()=>boolean; }
let nav:((path:string,replace:boolean)=>void)|undefined;
export function App(config:{pages:Page[];initialRoute?:string;initialBinding?:Binding}) {
  let root:Element|undefined;
  let pageContainer:Container|undefined;
  let appContainer:Container|undefined;
  let mounted=false;
  function clearPage() {
    const errors:unknown[]=[];
    if(root) { for(const c of Array.from(root.childNodes)) {try{disposeNode(c)}catch(e){errors.push(e)}} root.replaceChildren(); }
    const previous=pageContainer; pageContainer=undefined;
    if(previous) { try{previous.close()}catch(e){errors.push(e)} }
    if(appContainer) container=appContainer;
    if(errors.length) throw new AggregateError(errors,'LC page cleanup failed');
  }
  function render() {
    if(!root||!appContainer)return;
    let path=location.pathname;
    if(path==='/'&&config.initialRoute){history.replaceState(null,'',config.initialRoute);path=config.initialRoute;}
    clearPage();
    pageContainer=new Container(appContainer); container=pageContainer;
    try {
      const page=config.pages.find(p=>p.name===path);
      if(!page){root.textContent='404 — Page not found';return;}
      if(page.guard&&!page.guard()){root.textContent='403 — Forbidden';return;}
      page.binding?.dependencies();
      const view=page.view(); append(root,view instanceof View?view.build():view);
    } catch(e) { try{clearPage()}catch(cleanup){console.error(cleanup)} throw e; }
  }
  function unmount() {
    if(!mounted)return;
    window.removeEventListener('popstate',render);
    try { clearPage(); } finally {
      try { appContainer?.close(); } finally { appContainer=undefined;root=undefined;container=new Container();nav=undefined;mounted=false; }
    }
  }
  return {mount(selector:string){
    if(mounted||nav)throw new Error('Only one LC app per page is supported');
    root=document.querySelector(selector)||undefined;if(!root)throw new Error('Mount point not found');
    appContainer=new Container();mounted=true;container=appContainer;
    try {
      nav=(path,replace)=>{if(!path.startsWith('/')||path.startsWith('//')||path.includes('\\'))throw new Error('Expected local path');history[replace?'replaceState':'pushState'](null,'',path);render();};
      config.initialBinding?.dependencies(); window.addEventListener('popstate',render); render();
    } catch(e) { try{unmount()}catch(cleanup){console.error(cleanup)} throw e; }
  },unmount};
}
// Global app bindings can be accessed explicitly through shared dependencies.
const shared=new Container();
const globalValues=new Map<string,string>();
export const LC={rx,effect,batch,computed,watch,obx,h,Controller,Model,View,Binding,App,put:<T>(key:Constructor<T>,v:T)=>container.put(key,v),lazyPut:<T>(key:Constructor<T>,f:()=>T)=>container.lazyPut(key,f),find:<T>(key:Constructor<T>)=>container.find(key),shared,global:{set:(key:string,value:string)=>globalValues.set(key,value),get:(key:string)=>globalValues.get(key)},toNamed:(path:string)=>nav?.(path,false),offNamed:(path:string)=>nav?.(path,true),back:()=>history.back(),connect:async<T>(url:string,init?:RequestInit):Promise<T>=>{const res=await fetch(url,init);if(!res.ok)throw new Error(`HTTP ${res.status}`);return res.json() as Promise<T>;},Text:(p:{value:string})=>h('span',null,p.value),Button:(p:{title:string,onClick:()=>void})=>h('button',{type:'button',onClick:p.onClick},p.title),Container:(p:{children:Child})=>h('div',null,p.children),Column:(p:{children:Child})=>h('div',{style:{display:'flex',flexDirection:'column'}},p.children)};
