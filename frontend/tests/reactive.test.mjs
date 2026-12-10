import test from 'node:test';import assert from 'node:assert/strict';import {LC} from '../dist/index.js';
test('reactivity, batch and disposal',()=>{const a=LC.rx(1), b=LC.rx(2);const vals=[];const stop=LC.effect(()=>vals.push(a.value+b.value));LC.batch(()=>{a.value=3;b.value=4});stop();a.value=5;assert.deepEqual(vals,[3,7]);});
test('dynamic dependency',()=>{const flag=LC.rx(true),a=LC.rx(1),b=LC.rx(2);let runs=0;const stop=LC.effect(()=>{runs++;return flag.value?a.value:b.value});flag.value=false;a.value=5;assert.equal(runs,2);stop();});
test('DI lifecycle',()=>{class C extends LC.Controller{onInit(){this.started=true;}}LC.lazyPut(C,()=>new C());assert.equal(LC.find(C).started,true);assert.equal(LC.find(C),LC.find(C));});
