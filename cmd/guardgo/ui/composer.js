"use strict";
const live = model.live;
const groups = {
  required_paths:"Required files",protected_paths:"Protected paths",standards:"Standards",
  component_contracts:"Components",validation_checks:"Independent checks",layers:"Architecture layers",
  file_rules:"Filename rules",text_rules:"Text rules",new_text_rules:"New text rules",
};
let graphGroup="required_paths", graphIndex=0, graphPage=0;
let scan=model.preview?{report:model.preview,complete:!array(model.preview,"diagnostics").some(d=>d.rule.startsWith("SYS."))}:null;
let tested=scan?JSON.stringify(original):"",busy=false;
const revisions={active:live?.active_revision||"",draft:live?.draft_revision||""};
let previousDraft=JSON.stringify(draft),history=[];
window.rememberDraft=()=>{
  const now=JSON.stringify(draft);
  if(now!==previousDraft){history.push(previousDraft);if(history.length>25)history.shift();previousDraft=now;}
  $("undo-node").disabled=!history.length;
};
$("undo-node").onclick=()=>{if(!safeToSwitch()||!history.length)return;previousDraft=history.pop();draft=JSON.parse(previousDraft);render();notice("Last draft change undone.");};
function actionButton(label,fn,cls){const b=el("button",label,cls);b.type="button";b.onclick=fn;return b;}
function keyOf(v){return typeof v==="string"?v:v.id||v.name;}
function findRule(d){
 for(const [k] of Object.entries(groups)){
  const idx=array(draft,k).findIndex(v=>typeof v==="string"?(k==="required_paths"&&d.rule==="ARCH.REQUIRED_PATH"&&d.path===v):d.rule===v.id||(k==="component_contracts"&&d.message.startsWith("["+v.id+"]")));
  if(idx>=0)return [k,idx];
 }
}
function selectNode(group,index){graphGroup=group;graphIndex=index;graphPage=0;$("graph-search").value="";navigate("composer");}
function connections(v){
 if(typeof v==="string")return [{label:v,kind:graphGroup==="required_paths"?"Required path":"Protected path"}];
 const list=[];for(const [field,kind] of [["paths","File scope"],["roots","Folder scope"],["may_import","May import"],["requires_checks","Needs check"]]){
  for(const name of array(v,field))list.push({label:name,kind,field});
 }
 for(const cond of array(v,"required"))for(const name of array(cond,"any_of"))list.push({label:name,kind:"Required inside folder"});
 if(graphGroup==="validation_checks")list.push({label:array(v,"command").join(" "),kind:"External command"});
 if(!list.length)list.push({label:v.instruction||v.message||"Project-wide",kind:"Applies to"});
 return list;
}
function drawWires(){
 const g=$("graph"),svg=$("wires");svg.replaceChildren();
 if(tab!=="composer"||g.clientWidth<540)return;
 const rect=g.getBoundingClientRect(),ns="http://www.w3.org/2000/svg";
 const wire=(a,b,active)=>{if(!a||!b)return;const x=a.getBoundingClientRect(),y=b.getBoundingClientRect();
 const x1=x.right-rect.left-1,y1=x.top+x.height/2-rect.top,x2=y.left-rect.left,y2=y.top+y.height/2-rect.top,m=(x1+x2)/2;
 const path=document.createElementNS(ns,"path");path.setAttribute("d",`M${x1} ${y1} C${m} ${y1},${m} ${y2},${x2} ${y2}`);if(active)path.setAttribute("class","active");svg.append(path);};
 for(const n of $("graph-nodes").querySelectorAll(".gn"))wire($("graph-root"),n,n.getAttribute("aria-pressed")==="true");
 for(const n of $("graph-edges").querySelectorAll(".gn"))wire($("graph-nodes").querySelector('[aria-pressed="true"]'),n,true);
}
function renderGraph(){
 const select=$("graph-group");select.replaceChildren();
 for(const [k,label] of Object.entries(groups)){const o=el("option",label+" ("+array(draft,k).length+")");o.value=k;select.append(o);}select.value=graphGroup;
 $("graph-root").textContent=draft.project;
 const list=$("graph-nodes"),edges=$("graph-edges"),panel=$("graph-inspector");
 list.replaceChildren();edges.replaceChildren();panel.replaceChildren();
 const items=array(draft,graphGroup),q=$("graph-search").value.trim().toLowerCase();
 const found=items.map((v,i)=>({v,i})).filter(x=>!q||JSON.stringify(x.v).toLowerCase().includes(q));
 if(!found.some(x=>x.i===graphIndex))graphIndex=found[0]?.i??-1;
 const pageSize=5;graphPage=Math.max(0,Math.floor(found.findIndex(x=>x.i===graphIndex)/pageSize));
 const rows=found.slice(graphPage*pageSize,(graphPage+1)*pageSize);
 for(const {v,i} of rows){
  const n=actionButton(keyOf(v),()=>{if(safeToSwitch()){graphIndex=i;renderGraph();}},"gn");
  n.setAttribute("aria-pressed",String(i===graphIndex));list.append(n);
 }
 if(!rows.length)list.append(el("p",q?"No matching rules.":"No rules in this group yet.","empty"));
 if(found.length>pageSize){
  const c=el("div",undefined,"graph-pages");
  for(const [label,p] of [["Previous",graphPage-1],["Next",graphPage+1]]){const b=actionButton(label,()=>{if(safeToSwitch()){graphIndex=found[p*pageSize].i;renderGraph();}});b.disabled=p<0||p*pageSize>=found.length;c.append(b);}list.append(c);
 }
 const v=items[graphIndex];
 if(v===undefined){panel.append(el("p",q?"Clear your search to see other rules.":"Start with one rule. You can try it before saving.","muted"),actionButton("Choose a rule to add",()=>{window.fromComposer=true;navigate("setup");}));return;}
 for(const c of connections(v)){
  const group=c.field==="may_import"?"layers":c.field==="requires_checks"?"validation_checks":"";
  const idx=group?array(draft,group).findIndex(x=>keyOf(x)===c.label):-1;
  const n=idx>=0?actionButton("",()=>{if(safeToSwitch())selectNode(group,idx);},"gn outcome"):el("div",undefined,"gn outcome");
  n.append(el("small",c.kind),el("strong",c.label));edges.append(n);
 }
 panel.append(el("div","Selected rule","eyebrow"),el("h3",keyOf(v)));
 if(typeof v==="string"){
  const input=el("input");input.id="node-path";input.value=v;const label=el("label","Path or pattern");label.htmlFor=input.id;input.oninput=markDirty;panel.append(label,input);
  panel.append(actionButton("Update path",()=>{const n=input.value.trim();if(!n||n.includes("\\")||n.split("/").some(x=>x===".."||x==="."||!x))return notice("Enter a project-relative path.","error");if(n!==v&&items.includes(n))return notice("This path already exists.","error");items[graphIndex]=n;clearDirty();render();notice("Path updated in draft.","success");}),actionButton("Discard edit",()=>{clearDirty();render();}));
 }else{
  panel.append(el("p",v.instruction||v.description||v.message||"Edit how this rule applies to your project.","muted"));
  panel.append(actionButton("Edit rule",()=>{if(studioCatalog.byId[graphGroup]?.path)window.studioWorkbench.open(graphGroup,graphIndex);else if(itemTabs.includes(graphGroup))navigate(graphGroup,graphIndex);else navigate("json");}));
  const relation=graphGroup==="layers"?["may_import","layers","Allowed layer"]:graphGroup==="standards"&&v.severity!=="advisory"?["requires_checks","validation_checks","Required check"]:null;
  if(relation){
   const [key,target,label]=relation,current=array(v,key),choices=array(draft,target).map(keyOf).filter(x=>x!==keyOf(v)&&!current.includes(x));
   const area=el("div",undefined,"links-editor");area.append(el("strong",label+" connections"));
   for(const name of current){area.append(actionButton("Disconnect "+name,()=>{
    if(key==="requires_checks"&&v.severity==="acceptance"&&current.length===1)return notice("This standard needs at least one check. Connect another one first.","error");
    v[key]=current.filter(x=>x!==name);render();notice("Connection removed from draft.");}));}
   if(choices.length){const picker=el("select");picker.id="link-target";picker.setAttribute("aria-label",label);for(const n of choices)picker.append(el("option",n));area.append(picker,actionButton("Connect",()=>{v[key]=[...current,picker.value];render();notice("Connection added to draft.","success");}));}
   if(!choices.length&&!current.length)area.append(el("small","Create another "+(target==="layers"?"layer":"check")+" to connect it.","muted"));panel.append(area);
  }
 }
 panel.append(actionButton("Remove rule",()=>{if(!safeToSwitch()||!confirm("Remove this rule from the draft?"))return;items.splice(graphIndex,1);render();notice("Rule removed. Use Undo to restore it.");},"danger"));
 requestAnimationFrame(drawWires);
}
new ResizeObserver(drawWires).observe($("graph"));
$("graph-group").onchange=()=>{if(!safeToSwitch()){$("graph-group").value=graphGroup;return;}graphGroup=$("graph-group").value;graphIndex=0;$("graph-search").value="";renderGraph();};
$("graph-search").oninput=()=>{if(safeToSwitch())renderGraph();};
$("new-node").onclick=()=>{if(!safeToSwitch())return;window.fromComposer=true;navigate("setup");};
function renderResults(){
 const list=$("scan-findings"),metrics=$("scan-metrics"),delta=$("scan-delta");list.replaceChildren();metrics.replaceChildren();delta.replaceChildren();
 $("compare-test")?.toggleAttribute("disabled",busy||!revisions.active);
 if(!scan){$("scan-status").textContent=live?"Ready for your first test. Test the draft to see what your current files pass or break.":"No scan was included in this copy. Open Studio in your project to run a test.";return;}
 const rep=scan.report,changed=tested!==JSON.stringify(draft);
 $("scan-status").textContent=(changed?"Draft changed since the last test. ":"")+(scan.complete===false?"Analysis incomplete. Check the tool diagnostics.":rep.errors?"Review the findings below.":"No errors in the configured static rules.")+(live?" Test again after changing files.":" Saved snapshot.");
 for(const [k,v] of [["Files",rep.files],["Errors",rep.errors],["Warnings",rep.warnings],["Checks pending",array(rep,"pending_validation_checks").length]]){const m=el("div");m.append(el("b",String(v)),el("span",k));metrics.append(m);}
 if(scan.delta){const d=scan.delta;delta.append(el("p",array(d,"introduced").length+" introduced · "+array(d,"resolved").length+" removed · "+d.unchanged+" unchanged findings. Both policies were tested on the current files.","notice"));}
 const findings=array(rep,"diagnostics"),q=$("scan-filter").value.toLowerCase(),visible=findings.filter(d=>!q||[d.path,d.message,d.rule,d.severity].join(" ").toLowerCase().includes(q));
 for(const d of visible.slice(0,120)){const row=el("article",undefined,"scan-row");row.append(el("small",(d.suppressed?"Waived":d.severity)+" · "+d.rule),el("strong",d.message),el("code",d.path+":"+d.line));if(d.hint)row.append(el("p",d.hint));const node=findRule(d);if(node)row.append(actionButton("Show rule",()=>selectNode(...node)));if(window.studioWorkbench?.canExcept(d))row.append(actionButton("Create an exception",()=>window.studioWorkbench.fromFinding(d)));if(node&&studioCatalog.byId[node[0]]?.path)row.append(actionButton("Edit visually",()=>window.studioWorkbench.open(node[0],node[1])));if(node&&d.rule==="ARCH.REQUIRED_PATH"&&structureRules.parse(d.path))row.append(actionButton("Show in folder tree",()=>window.structureEditor.openPattern(d.path)));list.append(row);}
 if(!visible.length)list.append(el("p",q?"No results match this search.":"No findings to fix.","empty"));
 if(visible.length>120)list.append(el("p","Showing the first 120 results. Search to narrow the list.","small"));
 if(array(rep,"pending_validation_checks").length)list.append(el("p","Still needs independent evidence: "+rep.pending_validation_checks.join(", "),"muted"));
 $("results-count").textContent=String(findings.length);
}
$("scan-filter").oninput=renderResults;
async function api(action,payload){
 const r=await fetch("api/"+action,{method:"POST",headers:{"Content-Type":"application/json","X-GuardGo-Studio":"1"},body:JSON.stringify(payload)});
 const data=await r.json();if(!r.ok)throw Error(data.error||"Request failed.");return data;
}
async function task(fn){
 if(busy||!safeToSwitch())return;busy=true;
 const buttons=Array.from(document.querySelectorAll("#test-now,#run-test,#save-now,#adopt,#install-ci,#compare-test,#reload,#import-file"));
 buttons.forEach(b=>b.disabled=true);
 const work=$("workspace");work.inert=true;$("sections").inert=true;
 try{await fn();}catch(e){notice(e.message||"Could not reach Studio. Check that the local command is still running.","error");}
 finally{busy=false;work.inert=false;$("sections").inert=false;buttons.forEach(b=>b.disabled=false);if($("compare-test"))$("compare-test").disabled=!revisions.active;window.refreshStudioBadges?.();window.renderGuideView?.();}
}
if(live){
 const test=(compare)=>task(async()=>{navigate("results");$("scan-status").textContent="Checking the project files…";const result=await api("test",{policy:draft,compare});scan=result;tested=JSON.stringify(draft);renderResults();notice("Test finished. The project policy is unchanged.","success");});
 $("test-now").onclick=$("run-test").onclick=()=>test(false);
 $("compare-test").onclick=()=>test(true);
 $("save-now").onclick=()=>task(async()=>{const r=await api("save",{policy:draft,revision:revisions.draft});revisions.draft=r.revision;exportedDraft=JSON.stringify(draft);window.onStudioSaved?.(false);notice("Saved draft to "+r.path+". It will reopen with this project.","success");});
 $("adopt").onclick=()=>{if(!confirm("Use this draft as .guardgo.json for future checks? An existing policy will be backed up."))return;
 task(async()=>{const saved=await api("save",{policy:draft,revision:revisions.draft});revisions.draft=saved.revision;exportedDraft=JSON.stringify(draft);window.onStudioSaved?.(false);const r=await api("apply",{policy:draft,revision:revisions.active});revisions.active=r.revision;window.onStudioSaved?.(true);notice("Project policy updated."+(r.backup?" Previous copy: "+r.backup:""),"success");});};
 $("reload").onclick=()=>{if(confirm("Reload from disk and discard any unsaved changes?")){clearDirty();exportedDraft=JSON.stringify(draft);location.reload();}};
 $("install-ci").onclick=()=>task(async()=>{const r=await api("ci",{});live.workflow="present";notice(r.message+". Commit the policy and workflow to enable pull-request checks.","success");});
}
$("import-file").onchange=()=>{const file=$("import-file").files[0];$("import-file").value="";if(!file||!safeToSwitch())return;
 if(JSON.stringify(draft)!==exportedDraft&&!confirm("Replace the current editor draft with this file?"))return;
 task(async()=>{if(file.size>4194304)throw Error("Choose a policy smaller than 4 MiB.");const raw=await file.text();const next=live?(await api("import",{name:file.name,content:raw})).policy:JSON.parse(raw);
 checkShape(next);draft=next;graphGroup=array(next,"required_paths").length?"required_paths":Object.keys(groups).find(k=>array(next,k).length)||"required_paths";graphIndex=0;clearDirty();navigate("composer");notice("Imported "+file.name+" into the editor. Save to keep the draft.","success");});};
if(scan)$("results-count").textContent=String(array(scan.report,"diagnostics").length);
render();
