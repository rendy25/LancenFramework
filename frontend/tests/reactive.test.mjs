import test from 'node:test';import assert from 'node:assert/strict';import {LC} from '../dist/index.js';
test('reactivity, batch and disposal',()=>{const a=LC.rx(1), b=LC.rx(2);const vals=[];const stop=LC.effect(()=>vals.push(a.value+b.value));LC.batch(()=>{a.value=3;b.value=4});stop();a.value=5;assert.deepEqual(vals,[3,7]);});
test('dynamic dependency',()=>{const flag=LC.rx(true),a=LC.rx(1),b=LC.rx(2);let runs=0;const stop=LC.effect(()=>{runs++;return flag.value?a.value:b.value});flag.value=false;a.value=5;assert.equal(runs,2);stop();});
test('DI lifecycle',()=>{class C extends LC.Controller{onInit(){this.started=true;}}LC.lazyPut(C,()=>new C());assert.equal(LC.find(C).started,true);assert.equal(LC.find(C),LC.find(C));});

test('controller cleanup runs once, including after a failing cleanup',()=>{
 const calls=[];class C extends LC.Controller{onClose(){calls.push('close')}}
 const c=new C();c.own(()=>calls.push('first'));c.own(()=>{calls.push('second');throw Error('cleanup')});
 assert.throws(()=>c.dispose(),AggregateError);c.dispose();assert.deepEqual(calls,['second','first','close']);
});
test('dependency cycle fails consistently',()=>{
 class A extends LC.Controller{} class B extends LC.Controller{}
 LC.lazyPut(A,()=>{LC.find(B);return new A()});LC.lazyPut(B,()=>{LC.find(A);return new B()});
 assert.throws(()=>LC.find(A),/Circular LC dependency/);assert.throws(()=>LC.find(A),/Circular LC dependency/);
});
test('failed initialization is not retried and controller is disposed',()=>{
 let initialized=0,closed=0;class C extends LC.Controller{onInit(){initialized++;throw Error('init failed')}onClose(){closed++}}
 LC.lazyPut(C,()=>new C());assert.throws(()=>LC.find(C),/init failed/);assert.throws(()=>LC.find(C),/init failed/);assert.equal(initialized,1);assert.equal(closed,1);
});
test('failed mount releases app ownership and permits retry',()=>{
 const listeners=new Set();const root={childNodes:[],replaceChildren(){this.childNodes=[]},textContent:''};
 globalThis.document={querySelector:()=>root};globalThis.window={addEventListener:(n,f)=>listeners.add(f),removeEventListener:(n,f)=>listeners.delete(f)};globalThis.location={pathname:'/missing'};
 let attempts=0;class B extends LC.Binding{dependencies(){if(++attempts===1)throw Error('binding failed')}}
 const app=LC.App({pages:[],initialBinding:new B()});
 try{assert.throws(()=>app.mount('#app'),/binding failed/);assert.equal(listeners.size,0);app.mount('#app');assert.equal(listeners.size,1);app.unmount();assert.equal(listeners.size,0);app.mount('#app');app.unmount();}finally{delete globalThis.document;delete globalThis.window;delete globalThis.location}
});
