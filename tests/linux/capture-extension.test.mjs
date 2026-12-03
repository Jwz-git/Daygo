import {test} from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {readFile} from 'node:fs/promises';
const policySource=await readFile(new URL('../../native/linux/gnome-extension/policy.js',import.meta.url),'utf8');
const extensionSource=await readFile(new URL('../../native/linux/gnome-extension/extension.js',import.meta.url),'utf8');
function fixture() {
 let finish, shots=0, writes=0;
 const monitor={x:100,y:20,width:800,height:600,index:0};
 const Main={sessionMode:{currentMode:'user',isLocked:false},screenShield:{locked:false},layoutManager:{primaryMonitor:monitor,monitors:[monitor]}};
 class Screenshot {
  screenshot_area(...args){shots++;assert.deepEqual(args.slice(0,4),[100,20,800,600]);return new Promise(resolve=>{finish=resolve;});}
 }
 const stream={close(){this.closed=true;},is_closed(){return !!this.closed;},steal_as_bytes(){return {get_size:()=>3,get_data:()=>new Uint8Array([1,2,3])};}};
 const scope={Extension:class{},Main,Shell:{Screenshot,WindowTracker:{get_default:()=>({get_window_app:()=>({get_id:()=> 'private.desktop'})})}},Gio:{MemoryOutputStream:{new_resizable:()=>{writes++;return stream;}}},GLib:{get_monotonic_time:()=>10000000,Variant:class{constructor(signature,value){this.value=value;}}},global:{display:{focus_window:{},get_monitor_scale:()=>1},stage:{width:1000,height:800}},Uint8Array};
 vm.createContext(scope);
 vm.runInContext(policySource.replace('export function','function')+'\n'+extensionSource.replace(/^import .*;\n/gm,'').replace('export default class DaygoCapture','globalThis.DaygoCapture = class DaygoCapture'),scope);
 const ext=new scope.DaygoCapture();ext._enabled=true;ext._token='token';ext._generation=0;
 const replies=[];
 const call=(blocked=[],token='token')=>ext.CaptureAsync([token,blocked,false],{return_value:v=>replies.push(v.value)});
 return {ext,Main,replies,call,complete:()=>finish(),shots:()=>shots,writes:()=>writes};
}
test('unauthorized, locked and excluded requests never ask for pixels',async()=>{
 for(const kind of ['token','lock','background','foreground']){
  const f=fixture();if(kind==='lock')f.Main.screenShield.locked=true;
  await f.call(kind==='background'?['other.desktop']:kind==='foreground'?['private.desktop']:[],kind==='token'?'bad':'token');
  assert.equal(f.shots(),0);assert.equal(f.writes(),0);
  assert.equal(f.replies[0][0],{token:'permission_denied',lock:'permission_denied',background:'privacy_unsupported',foreground:'blocked'}[kind]);
 }
});
test('one primary-monitor screenshot per request and no timer',async()=>{
 const f=fixture();const pending=f.call();assert.equal(f.shots(),1);f.complete();await pending;
 assert.equal(f.replies[0][0],'written');assert.deepEqual([...f.replies[0][1]],[1,2,3]);assert.equal(f.ext._busy,false);
});
test('lock, session transition and extension re-enable discard in-flight pixels',async()=>{
 for(const transition of ['lock','generation','token','disabled']){
  const f=fixture();const pending=f.call();
  if(transition==='lock')f.Main.screenShield.locked=true;
  if(transition==='generation')f.ext._generation++;
  if(transition==='token')f.ext._token='new-token';
  if(transition==='disabled')f.ext._enabled=false;
  f.complete();await pending;
  assert.equal(f.replies[0][0],'permission_denied');assert.equal(f.replies[0][1].length,0);
 }
});
test('overlap rejected while original request remains owned',async()=>{
 const f=fixture();const first=f.call();await f.call();assert.equal(f.replies[0][0],'native');assert.equal(Boolean(f.ext._busy),true);
 f.complete();await first;assert.equal(f.shots(),1);assert.equal(f.replies[1][0],'written');
});

test('Ubuntu user-derived session can capture, greeter cannot',async()=>{
 const f=fixture();f.Main.sessionMode.currentMode='ubuntu';f.Main.sessionMode.parentMode='user';
 const pending=f.call();f.complete();await pending;assert.equal(f.replies[0][0],'written');
 const g=fixture();g.Main.sessionMode.isGreeter=true;await g.call();assert.equal(g.shots(),0);assert.equal(g.replies[0][0],'permission_denied');
});

test('sleep and resume hold reject pixels',async()=>{
 for(const state of [{_sleeping:true},{_resumeAfter:15000000}]){
  const f=fixture();Object.assign(f.ext,state);await f.call();assert.equal(f.shots(),0);assert.equal(f.replies[0][0],'permission_denied');
 }
});

test('completion from a disabled generation cannot clear a new request owner',async()=>{
 const f=fixture();const pending=f.call();const nextOwner={};f.ext._token='new-token';f.ext._busy=nextOwner;
 f.complete();await pending;assert.equal(f.ext._busy,nextOwner);assert.equal(f.replies[0][0],'permission_denied');
});
