"use strict";
const decisions={commit:"Commit exists",pull_request:"Pull request opened",policy:"Project rules pass",merged:"Pull request merged",ready_for_review:"Ready for review",signed_commit:"Commit signature verified",allow:"Allow delivery",block:"Hold delivery"};
let flowSelection="",flowResult=null,flowProvenance="",flowAt="";
const flowData=()=>draft.delivery_flow||model.default_flow;
const editableFlow=()=>draft.delivery_flow??=copy(model.default_flow);
const byNode=(f,id)=>f.nodes.find(n=>n.id===id);
const terminalNode=n=>n.kind==="allow"||n.kind==="block";
const routeKey=()=> $("flow-phase").value==="after"?"after_merge":"before_merge";
function flowSelect(options,value,label){const s=el("select");s.setAttribute("aria-label",label);for(const n of options){const o=el("option",n.name);o.value=n.value;s.append(o);}s.value=value;return s;}
function layersFor(f){
 const start=f[routeKey()],depth=Object.create(null),vis=new Set();
 function visit(id,level){if(level>32||vis.has(id)||depth[id]>=level)return;const n=byNode(f,id);if(!n)return;depth[id]=level;vis.add(id);if(!terminalNode(n)){visit(n.yes,level+1);visit(n.no,level+1);}vis.delete(id);}
 visit(start,0);return depth;
}
function flowWire(svg,src,dst,yes){
 const map=$("flow-map").getBoundingClientRect(),a=src.getBoundingClientRect(),b=dst.getBoundingClientRect(),ns="http://www.w3.org/2000/svg";
 const x1=a.right-map.left,y1=a.top+a.height*(yes?.33:.72)-map.top,x2=b.left-map.left,y2=b.top+b.height*(yes?.40:.70)-map.top,mid=(x1+x2)/2;
 const p=document.createElementNS(ns,"path");p.setAttribute("d",`M${x1} ${y1} C${mid} ${y1},${mid} ${y2},${x2-4} ${y2}`);p.setAttribute("class",yes?"yes-edge":"no-edge");p.setAttribute("marker-end",yes?"url(#yes-arrow)":"url(#no-arrow)");svg.append(p);
}
function flowWires(){
 if(tab!=="flow")return;const svg=$("flow-wires");for(const n of Array.from(svg.children))if(n.tagName.toLowerCase()!=="defs")n.remove();
 const f=flowData();for(const n of f.nodes){const src=$("fn-"+n.id);if(!src||terminalNode(n))continue;for(const yes of [true,false]){const dst=$("fn-"+(yes?n.yes:n.no));if(dst)flowWire(svg,src,dst,yes);}}
}
function renderFlow(){
 const f=flowData(),depth=layersFor(f),list=$("flow-nodes");list.replaceChildren();
 if(!byNode(f,flowSelection)||depth[flowSelection]===undefined)flowSelection=f[routeKey()];
 const max=Math.max(0,...Object.values(depth));
 // A column per dependency depth keeps decisions and both branches legible.
 for(let d=0;d<=max;d++){
  const column=el("div",undefined,"flow-column");for(const n of f.nodes.filter(x=>depth[x.id]===d)){
   const b=actionButton("",()=>{if(safeToSwitch()){flowSelection=n.id;renderFlow();}},"flow-node "+n.kind);
   b.id="fn-"+n.id;b.setAttribute("aria-pressed",String(n.id===flowSelection));
   b.append(el("small",terminalNode(n)?"Outcome":n.id===f[routeKey()]?"Start · Decision":"Decision"),el("strong",decisions[n.kind]||n.kind));
   if(!terminalNode(n)){const br=el("span",undefined,"ports");br.append(el("span","Yes →"),el("span","No ⇢"));b.append(br);}
   if(flowAt===JSON.stringify(draft)&&flowResult?.steps.some(s=>s.node===n.id))b.classList.add("traced");
   column.append(b);
  }list.append(column);
 }
 const n=byNode(f,flowSelection),ins=$("flow-inspector");ins.replaceChildren();if(!n)return;
 ins.append(el("div","Selected node","eyebrow"),el("h3",decisions[n.kind]),el("small",n.id,"muted"));
 if(!terminalNode(n)){
  const fields=el("div",undefined,"graph-controls"),opts=f.nodes.filter(x=>x.id!==n.id).map(x=>({value:x.id,name:decisions[x.kind]+" · "+x.id}));
  for(const [k,text] of [["yes","If Yes, go to"],["no","If No, go to"]]){
   const label=el("label",text),sel=flowSelect(opts,n[k],text);sel.onchange=()=>{byNode(editableFlow(),n.id)[k]=sel.value;render();notice("Connection changed. Run a simulation to validate the route.");};label.append(sel);fields.append(label);
  }ins.append(fields);
  if(["commit","pull_request","merged"].includes(n.kind)){
   const label=el("label","Expected GitHub account (optional)"),input=el("input");input.id="flow-expect";input.value=n.actor||"";input.placeholder="Any account";input.oninput=markDirty;label.htmlFor=input.id;
   ins.append(label,input,actionButton("Set account",()=>{const v=input.value.trim(),node=byNode(editableFlow(),n.id);if(v)node.actor=v;else delete node.actor;clearDirty();render();notice("Account condition updated.");}),actionButton("Discard edit",()=>{clearDirty();render();}));
  }
  const add=el("div",undefined,"flow-insert"),label=el("label","Insert a decision on the Yes branch"),choices=Object.entries(decisions).filter(([k])=>!["allow","block","merged"].includes(k)).map(([value,name])=>({value,name}));
  const sel=flowSelect(choices,"ready_for_review","New decision");sel.id="flow-add-kind";label.htmlFor=sel.id;add.append(label,sel,actionButton("Insert decision",()=>{
   if(!safeToSwitch())return;const draftFlow=editableFlow(),src=byNode(draftFlow,n.id);if(draftFlow.nodes.length>=32)return notice("This flow already has 32 nodes.","error");let i=1,id;do{id=sel.value.replaceAll("_","-")+"-"+i++;}while(byNode(draftFlow,id));
   const hold=draftFlow.nodes.find(x=>x.kind==="block");if(!hold)return notice("The flow needs a Hold outcome.","error");
   draftFlow.nodes.push({id,kind:sel.value,yes:src.yes,no:hold.id});src.yes=id;flowSelection=id;render();notice("Decision connected to the existing Yes branch.","success");}));ins.append(add);
  if(![f.before_merge,f.after_merge].includes(n.id))ins.append(actionButton("Remove this decision",()=>{if(!safeToSwitch()||!confirm("Reconnect incoming edges to this node’s Yes branch and remove it?"))return;const fl=editableFlow();for(const x of fl.nodes){if(x.yes===n.id)x.yes=n.yes;if(x.no===n.id)x.no=n.yes;}fl.nodes=fl.nodes.filter(x=>x.id!==n.id);flowSelection="";render();notice("Decision removed. Test the route before saving.");},"danger"));
 }else ins.append(el("p",n.kind==="allow"?"The verified route can deliver this commit.":"The delivery stops here. The trace explains which check failed.","muted"));
 drawFlowTrace();requestAnimationFrame(flowWires);
}
function drawFlowTrace(){
 const box=$("flow-trace");box.replaceChildren();if(!flowResult)return;
 box.append(el("div",flowProvenance,"eyebrow"),el("h3",flowResult.allowed?"Allow delivery":"Hold delivery"),el("p",flowResult.reason));
 if(flowAt && flowAt!==JSON.stringify(draft))box.append(el("p","The draft has changed since this trace.","muted"));
 const ol=el("ol");for(const s of flowResult.steps){const li=el("li");li.append(el("b",(s.met?"Yes":"No")+" · "+s.node),el("span",s.detail+(s.next?" → "+s.next:"")));ol.append(li);}box.append(ol);
}
function offlineTrace(f,phase,facts){
 let id=f[phase==="after"?"after_merge":"before_merge"],reason="";const seen=new Set(),steps=[],proved=new Set();
 while(!seen.has(id)){seen.add(id);const n=byNode(f,id);if(!n)throw Error("Flow points to a missing decision.");
  if(terminalNode(n)){const allowed=n.kind==="allow";if(allowed&&["commit","pull_request","policy",...(phase==="after"?["merged"]:[])].some(k=>!proved.has(k)))throw Error("This route skips a required delivery decision.");
   steps.push({node:id,met:allowed,detail:n.kind});return {allowed,steps,reason:allowed?"This sample reaches Allow.":reason||"Delivery held."};}
  if(phase==="before"&&n.kind==="merged")throw Error("Merge checks belong to the after-merge route.");
  const fact=facts[n.kind]||{},ok=fact.met&&(!n.actor||n.actor.toLowerCase()===fact.actor.toLowerCase()),next=ok?n.yes:n.no;
  if(ok)proved.add(n.kind);else{proved.delete(n.kind);reason="Sample failed at "+id;}
  steps.push({node:id,met:!!ok,detail:fact.detail+(n.actor?" · expects "+n.actor:""),next});id=next;
 }throw Error("This route has a cycle.");
}
function scenario(){
 const facts={};for(const [kind] of Object.entries(decisions)){const input=$("fact-"+kind);if(input)facts[kind]={met:input.checked,actor:$("flow-actor").value.trim(),detail:"Sample · "+decisions[kind]+(input.checked?" · yes":" · no")};}return facts;
}
for(const [k,title] of Object.entries(decisions)){if(["allow","block"].includes(k))continue;const l=el("label"),c=el("input");c.type="checkbox";c.id="fact-"+k;c.checked=!["merged","signed_commit"].includes(k);l.append(c,document.createTextNode(title));$("flow-facts").append(l);}
$("flow-phase").onchange=()=>{flowSelection="";flowResult=null;renderFlow();};
$("reset-flow").onclick=()=>{if(!confirm("Restore the standard delivery decisions in this draft?"))return;clearDirty();draft.delivery_flow=copy(model.default_flow);flowSelection="";flowResult=null;render();};
$("flow-sim").onclick=()=>task(async()=>{const phase=$("flow-phase").value,facts=scenario();
 flowResult=live?(await api("flow",{policy:draft,phase,facts})).trace:offlineTrace(flowData(),phase,facts);flowAt=JSON.stringify(draft);flowProvenance="Practice · simulated facts";renderFlow();notice("Simulation finished. CI uses independent GitHub evidence.","success");});
if(live)$("flow-last").onclick=()=>task(async()=>{const r=await api("last-delivery",{});flowResult=r.trace;flowAt="";flowProvenance="Saved local report · "+r.commit.slice(0,12)+(r.pull_request?" · PR #"+r.pull_request:"");drawFlowTrace();notice("Opened the last CLI report. A saved report does not authorize a merge.");});
new ResizeObserver(flowWires).observe($("flow-map"));
function openLinkedFlow(){if(location.hash==="#flow")navigate("flow");}
window.addEventListener("hashchange",openLinkedFlow);
openLinkedFlow();
