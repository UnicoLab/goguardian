"use strict";

window.structureEditor = (() => {
  const R=structureRules, rootLabel="Project root", rows=new Map(), collapsed=new Set();
  const rules=()=>Array.isArray(draft.required_paths)?draft.required_paths:[];
  let selectedPath="", lastCheck=null, checkMessage="", checking=false, dragPath=null, dialogAction=null, browseSeq=0;
  let current=R.build([]),visible=[];
  const dialog=$("structure-dialog"),fields=$("structure-fields"),submit=$("structure-submit");
  const button=(label,fn,cls)=>actionButton(label,fn,cls);
  const numberOf=(n,word)=>n+" "+word+(n===1?"":"s");
  const signature=()=>JSON.stringify([rules(),draft.ignore||[]]);
  const fresh=()=>lastCheck&&lastCheck.key===signature();
  const displayPath=path=>path||rootLabel;
  const selectedFolder=()=>{const n=current.nodes.get(selectedPath);return n&&R.isFolder(n)?n.path:R.parent(selectedPath);};
  function icon(kind){
    const ns="http://www.w3.org/2000/svg",s=document.createElementNS(ns,"svg"),p=document.createElementNS(ns,"path");
    s.setAttribute("viewBox","0 0 24 24");s.setAttribute("class","structure-icon "+kind);s.setAttribute("aria-hidden","true");
    p.setAttribute("d",kind==="folder"?"M3 7V5.8A1.8 1.8 0 0 1 4.8 4h5l2 2.5h7.4A1.8 1.8 0 0 1 21 8.3V18a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Zm.5 2h17":"M6 3.5h8l4.5 4.8V20a.7.7 0 0 1-.7.7H6a.7.7 0 0 1-.7-.7V4.2a.7.7 0 0 1 .7-.7ZM14 4v5h4M8.5 13h7m-7 3h5");
    s.append(p);return s;
  }
  function reveal(path){for(let p=R.parent(path);;p=R.parent(p)){collapsed.delete(p);if(!p)break;}}
  function select(path,focus=false){
    selectedPath=path;reveal(path);redraw();
    if(focus)rows.get(selectedPath)?.focus({preventScroll:true});
  }
  function change(next,path,message){
    draft.required_paths=next;selectedPath=path;reveal(path);checkMessage="";
    render();notice(message,"success");
  }
  function totals(){
    const stats=new Map(),isFresh=fresh();
    for(const n of Array.from(current.nodes.values()).reverse()){
      const own=n.files.concat(n.folders);
      let count=own.length,missing=isFresh?own.filter(v=>!lastCheck.matches.get(v)).length:0;
      for(const child of n.children.values()){const q=stats.get(child.path);count+=q.count;missing+=q.missing;}
      stats.set(n.path,{count,missing});
    }
    return stats;
  }
  function toggle(path,focus=true){
    if(collapsed.has(path))collapsed.delete(path);else collapsed.add(path);
    selectedPath=path;redraw();if(focus)rows.get(path)?.focus({preventScroll:true});
  }
  function keyNav(e,n,i){
    let target;
    switch(e.key){
      case "ArrowDown":target=visible[Math.min(i+1,visible.length-1)].n.path;break;
      case "ArrowUp":target=visible[Math.max(i-1,0)].n.path;break;
      case "Home":target="";break;
      case "End":target=visible[visible.length-1].n.path;break;
      case "ArrowRight":
        if(n.children.size&&collapsed.has(n.path)){e.preventDefault();toggle(n.path);return;}
        if(n.children.size)target=visible[i+1].n.path;break;
      case "ArrowLeft":
        if(n.children.size&&!collapsed.has(n.path)){e.preventDefault();toggle(n.path);return;}
        target=R.parent(n.path);break;
      case "Enter":case " ":if(n.children.size)toggle(n.path);break;
      case "F2":if(n.path)nameDialog("rename");break;
      case "Delete":if(n.path)removeDialog();break;
      default:return;
    }
    e.preventDefault();if(target!==undefined)select(target,true);
  }
  function drawTree(stats){
    const tree=$("structure-tree"),fragment=document.createDocumentFragment(),stack=[{n:current.root,level:1}];
    visible=[];rows.clear();
    while(stack.length){
      const entry=stack.pop(),{n,level}=entry,i=visible.length;
      visible.push(entry);
      const folder=R.isFolder(n),expanded=!collapsed.has(n.path),isSelected=selectedPath===n.path;
      const row=el("div",undefined,"structure-row");row.setAttribute("role","treeitem");row.tabIndex=isSelected?0:-1;
      row.setAttribute("aria-selected",String(isSelected));row.setAttribute("aria-level",String(level));
      row.setAttribute("aria-label",displayPath(n.path)+(n.path?(folder?" folder":" file"):""));row.dataset.path=n.path;
      row.style.setProperty("--tree-depth",String(Math.min(level-1,12)));
      const twist=el("span",n.children.size?(expanded?"▾":"▸"):"","tree-twist");twist.setAttribute("aria-hidden","true");
      if(n.children.size){row.setAttribute("aria-expanded",String(expanded));twist.onclick=e=>{e.stopPropagation();toggle(n.path);};}
      row.append(twist,icon(folder?"folder":"file"),el("span",n.path?n.name:rootLabel,"tree-name"));
      const t=stats.get(n.path);
      if(R.conflict(n))row.append(el("small","Conflict","tree-pill missing"));
      else if(fresh()&&t.count){
        const status=t.missing?(n.children.size?t.missing+" missing":"Missing"):(n.children.size?"All found":"Found");
        row.append(el("small",status,"tree-pill "+(t.missing?"missing":"found")));row.setAttribute("aria-description",status);
      }
      row.onclick=()=>select(n.path,true);
      row.onkeydown=e=>keyNav(e,n,i);
      row.draggable=!!n.path;
      row.ondragstart=e=>{dragPath=n.path;e.dataTransfer.setData("text/plain",n.path);e.dataTransfer.effectAllowed="move";};
      row.ondragend=()=>{dragPath=null;tree.querySelectorAll(".drop-target").forEach(v=>v.classList.remove("drop-target"));};
      row.ondragover=e=>{if(dragPath&&folder&&!R.within(n.path,dragPath)){e.preventDefault();e.dataTransfer.dropEffect="move";row.classList.add("drop-target");}};
      row.ondragleave=()=>row.classList.remove("drop-target");
      row.ondrop=e=>{e.preventDefault();row.classList.remove("drop-target");if(!dragPath||!folder)return;
        const from=dragPath;dragPath=null;const to=R.join(n.path,R.leaf(from));
        try{change(R.move(rules(),from,to),to,"Moved the layout rule. Files on disk are unchanged.");}
        catch(error){notice(error.message,"error");}};
      fragment.append(row);rows.set(n.path,row);
      if(expanded){const kids=Array.from(n.children.values()).sort(R.compare);for(let j=kids.length-1;j>=0;j--)stack.push({n:kids[j],level:level+1});}
    }
    tree.replaceChildren(fragment);
  }
  function drawDetail(stats){
    const n=current.nodes.get(selectedPath),detail=$("structure-detail"),folder=R.isFolder(n);
    const kind=n.path?(folder?"Folder":"File"):"Project";
    detail.replaceChildren(el("div",kind+" details","eyebrow"),el("h3",n.name||rootLabel));
    if(n.path)detail.append(el("code",n.path,"detail-path"));
    let text=n.path?(folder?(n.folders.length?"Requires at least one checked file anywhere inside this folder. Git does not track empty folders.":"This folder groups the rules below it. Its children determine what is required."):"Requires a regular file at this exact path."):"Select a folder and add the files you expect inside it. You can also pick items from your project or start with a template.";
    if(R.conflict(n))text="This path is required as both a file and a folder. Remove one of those requirements before applying the draft.";
    detail.append(el("p",text));
    if(folder)detail.append(button("Require a file in every subfolder",()=>openGuide(4,{parentFolder:n.path}),"text-btn"));
    if(fresh()){
      const own=n.files.concat(n.folders),example=own.map(v=>lastCheck.matches.get(v)).find(Boolean);
      if(example)detail.append(el("p","Found in the project · "+example,"tree-match"));
      else if(own.length)detail.append(el("p","Missing in the last structure check.","tree-missing"));
    }
    if(!n.path){detail.append(el("p","Rename or move an item to change its rule. You can drag a branch onto another folder.","small muted"));return;}
    const actions=el("div",undefined,"actions tree-item-actions");
    actions.append(button("Rename",()=>nameDialog("rename")),button("Move…",moveDialog),button("Remove…",removeDialog));
    detail.append(actions);
    if(folder&&!n.folders.length&&!n.files.length)detail.append(button("Require this folder too",()=>change(R.insert(rules(),[{path:n.path,kind:"folder"}]),n.path,"Added the folder requirement."),"text-btn"));
    if(R.conflict(n))detail.append(button("Remove the file requirement",()=>change(rules().filter(v=>!n.files.includes(v)),n.path,"Removed the conflicting file rule."),"text-btn"));
    if(folder&&n.children.size)detail.append(el("p",numberOf(stats.get(n.path).count,"requirement")+" in this branch.","small muted"));
  }
  function redraw(){
    current=R.build(rules());
    while(selectedPath&&!current.nodes.has(selectedPath))selectedPath=R.parent(selectedPath);
    const stats=totals();drawTree(stats);drawDetail(stats);
    $("structure-count").textContent=numberOf(stats.get("").count,"tree rule");
    $("structure-empty").hidden=current.root.children.size>0;
    $("structure-undo").disabled=!history.length;
    const patterns=$("structure-patterns");patterns.hidden=!current.patterns.length;
    $("structure-pattern-count").textContent=numberOf(current.patterns.length,"other path pattern");
    const list=$("structure-pattern-list");list.replaceChildren();
    for(const raw of current.patterns){const li=el("li");li.append(el("code",raw));if(fresh())li.append(el("small",lastCheck.matches.get(raw)?"Found":"Missing","tree-pill "+(lastCheck.matches.get(raw)?"found":"missing")));list.append(li);}
    if(live){
      const fb=$("structure-feedback");fb.classList.remove("checked","has-missing");
      if(checking)fb.textContent="Checking the project files…";
      else if(checkMessage)fb.textContent=checkMessage;
      else if(fresh()){
        const missing=rules().filter(p=>!lastCheck.matches.get(p)).length;
        fb.textContent=rules().length?(rules().length-missing)+" of "+numberOf(rules().length,"path requirement")+" met · "+missing+" missing. Check again after changing files.":"There are no file or folder requirements in this draft yet.";
        fb.classList.add(missing?"has-missing":"checked");
      }else fb.textContent=lastCheck?"The draft changed. Check the structure again for up-to-date results.":"Check the structure to see which rules your files meet.";
    }
    const repeated=(draft.component_contracts||[]).filter(c=>c.required?.length);
    $("structure-repeat").hidden=!repeated.length;
    $("structure-repeat-count").textContent=numberOf(repeated.length,"repeated layout");
    const entries=$("structure-repeat-list");entries.replaceChildren();
    for(const c of repeated){const li=el("li");li.append(el("strong",(c.roots||[]).join(", ")),document.createTextNode(" · "+c.required.map(r=>(r.any_of||[]).join(" or ")).join(", ")));entries.append(li);}
  }
  function openDialog(title,help,ok,handler){
    $("structure-dialog-title").textContent=title;$("structure-dialog-help").textContent=help;
    fields.replaceChildren();$("structure-error").textContent="";submit.textContent=ok;submit.disabled=false;dialogAction=handler;
    dialog.showModal();
  }
  function labelled(label,input){const l=el("label",label);l.htmlFor=input.id;fields.append(l,input);}
  $("structure-close").onclick=$("structure-cancel").onclick=()=>dialog.close();
  dialog.addEventListener("close",()=>{if(!dialog.open){browseSeq++;dialogAction=null;}});
  fields.addEventListener("input",()=>{$("structure-error").textContent="";},true);
  $("structure-form").onsubmit=e=>{
    e.preventDefault();if(!dialogAction)return;
    try{dialogAction();dialog.close();rows.get(selectedPath)?.focus({preventScroll:true});}
    catch(error){$("structure-error").textContent=error.message;}
  };
  function nameDialog(mode){
    const from=selectedPath,rename=mode==="rename",base=rename?R.parent(from):selectedFolder();
    const kind=rename?(R.isFolder(current.nodes.get(from))?"folder":"file"):mode;
    const input=el("input");input.id="structure-name";input.autocomplete="off";input.required=true;
    input.placeholder=kind==="folder"?"guides":"README.md";
    if(rename)input.value=R.leaf(from);
    openDialog(rename?"Rename "+kind:"New "+kind,rename?"Update this name everywhere in this branch of the draft. The files on disk stay in place.":"Add under "+displayPath(base)+".",rename?"Rename":"Add "+kind,()=>{
      const path=R.join(base,R.checkName(input.value));
      if(rename)change(R.move(rules(),from,path),path,"Renamed the layout rule.");
      else{
        const next=R.insert(rules(),[{path,kind}]);
        if(next.length===rules().length)throw Error("This "+kind+" is already required here.");
        change(next,path,"Added "+path+" to the draft.");
      }
    });
    labelled(kind==="folder"?"Folder name":"File name",input);input.focus();if(rename)input.select();
  }
  function moveDialog(){
    const from=selectedPath,selectEl=el("select");selectEl.id="structure-destination";
    openDialog("Move "+R.leaf(from),"Choose the folder where this branch should appear in the draft.","Move here",()=>{
      const to=R.join(selectEl.value,R.leaf(from));change(R.move(rules(),from,to),to,"Moved the layout rule.");
    });
    for(const n of Array.from(current.nodes.values()).filter(n=>R.isFolder(n)&&!n.files.length&&!R.within(n.path,from)).sort((a,b)=>a.path.localeCompare(b.path))){
      const o=el("option",displayPath(n.path));o.value=n.path;o.disabled=n.path===R.parent(from);selectEl.append(o);
    }
    const candidate=Array.from(selectEl.options).find(o=>!o.disabled);
    if(candidate)selectEl.value=candidate.value;
    else{submit.disabled=true;fields.append(el("p","Add another folder first to give this item a new destination.","guide-example"));}
    labelled("Destination folder",selectEl);selectEl.focus();
  }
  function removeDialog(){
    const from=selectedPath,next=R.remove(rules(),from);
    openDialog("Remove "+R.leaf(from)+"?","Remove "+numberOf(rules().length-next.length,"requirement")+" from the draft. Files on disk stay in place. Undo can restore the branch.","Remove from draft",()=>change(next,R.parent(from),"Removed the layout rules from this branch."));
    fields.append(el("code",from,"detail-path"));$("structure-cancel").focus();
  }
  const layouts=[
    {name:"Documentation",hint:"A docs home and a first guide.",paths:["docs/README.md","docs/guides/getting-started.md"]},
    {name:"Source and tests",hint:"Keep code and tests in separate folders.",paths:["README.md","src/","tests/"]},
    {name:"Go command",hint:"A module, command entry point and private packages.",paths:["go.mod","cmd/app/main.go","internal/"]},
    {name:"Paste my paths",hint:"Add your own layout, one path per line.",paths:[]}
  ];
  const fromLine=p=>({path:p.endsWith("/")?p.slice(0,-1):p,kind:p.endsWith("/")?"folder":"file"});
  function sketch(items){
    const t=R.build(R.insert([],items)),lines=[];
    function walk(n,prefix){
      const kids=Array.from(n.children.values()).sort(R.compare);
      kids.forEach((v,i)=>{const last=i===kids.length-1;lines.push(prefix+(last?"└── ":"├── ")+v.name+(R.isFolder(v)?"/":""));walk(v,prefix+(last?"    ":"│   "));});
    }
    walk(t.root,"");return lines.join("\n");
  }
  function templateDialog(){
    const base=selectedFolder(),picker=el("select"),blurb=el("p",undefined,"small muted");
    picker.id="structure-layout";const box=el("textarea");box.id="structure-paste";box.rows=4;
    box.placeholder="src/\nsrc/app.ts\ntests/app.test.ts";const label=el("label","One path per line. End a folder name with /.");label.htmlFor=box.id;
    const preview=el("pre",undefined,"structure-preview");preview.setAttribute("aria-label","Layout preview");
    const inputs=()=>Number(picker.value)===3?box.value.split(/\r?\n/u).map(s=>s.trim()).filter(Boolean):layouts[Number(picker.value)].paths;
    const entries=()=>inputs().map(fromLine);
    openDialog("Add a layout","Preview the rules to add under "+displayPath(base)+". Existing rules stay in your draft.","Add layout",()=>{
      const items=entries().map(v=>({path:R.join(base,v.path),kind:v.kind}));if(!items.length)throw Error("Add at least one path.");
      const next=R.insert(rules(),items),added=next.length-rules().length;
      const first=items[0].path.slice(base?base.length+1:0).split("/")[0];
      change(next,R.join(base,first),added?"Added "+numberOf(added,"layout rule")+".":"This layout was already in your draft.");
    });
    layouts.forEach((t,i)=>{const o=el("option",t.name);o.value=String(i);picker.append(o);});
    labelled("Starting layout",picker);fields.append(blurb,label,box,preview);
    function update(){
      const i=Number(picker.value);blurb.textContent=layouts[i].hint;box.hidden=label.hidden=i!==3;
      try{const items=entries();preview.textContent=items.length?sketch(items):"Your layout preview will appear here.";submit.disabled=!items.length;$("structure-error").textContent="";}
      catch(error){preview.textContent="";submit.disabled=true;$("structure-error").textContent=error.message;}
    }
    picker.onchange=update;box.oninput=update;update();picker.focus();
  }
  function browseDialog(){
    const picks=new Map();let dir="",offset=0,refresh=true;
    const nav=el("div",undefined,"structure-browse-nav"),place=el("strong"),status=el("p",undefined,"small muted");
    const list=el("div",undefined,"structure-browser"),pager=el("div",undefined,"actions");status.setAttribute("role","status");
    openDialog("Pick from your project","Choose existing files or folders to require. A selected folder needs at least one checked file inside.","Require selected",()=>{
      const items=Array.from(picks.values());if(!items.length)throw Error("Select at least one file or folder.");
      const next=R.insert(rules(),items);
      change(next,items[0].path,"Added selected project paths to the draft.");
    });
    const up=button("Up one folder",()=>{dir=R.parent(dir);offset=0;load();});
    nav.append(up,place);fields.append(nav,list,pager,status);
    function count(){submit.disabled=!picks.size;submit.textContent=picks.size?"Require selected ("+picks.size+")":"Require selected";}
    async function load(){
      const id=++browseSeq;up.disabled=!dir;place.textContent=displayPath(dir);list.replaceChildren();pager.replaceChildren();status.textContent="Reading file names…";count();
      try{
        const data=await api("structure-browse",{policy:draft,directory:dir,offset,refresh});refresh=false;
        if(!dialog.open||id!==browseSeq)return;
        for(const v of data.children||[]){
          const path=R.join(dir,v.name),row=el("div",undefined,"browser-row"),input=el("input");
          const n=current.nodes.get(path),already=!!n&&(v.kind==="folder"?n.folders.length:n.files.length)>0;
          input.type="checkbox";input.checked=already||picks.has(path);input.disabled=already;
          input.setAttribute("aria-label","Require "+path);input.onchange=()=>{if(input.checked)picks.set(path,{path,kind:v.kind});else picks.delete(path);count();};
          row.append(input,icon(v.kind));
          if(v.kind==="folder"){
            const open=button(v.name,()=>{dir=path;offset=0;load();},"browse-folder");open.setAttribute("aria-label","Open folder "+path);row.append(open);
          }else{const name=el("label",v.name);input.id="structure-pick-"+list.childElementCount;name.htmlFor=input.id;row.append(name);}
          if(already)row.append(el("small","In draft","mode-pill"));list.append(row);
        }
        if(!data.total)list.append(el("p","No checked files in this folder.","tree-empty"));
        status.textContent=data.total?"Showing "+(offset+1)+"–"+Math.min(offset+80,data.total)+" of "+data.total+" items. Ignored files and links are excluded.":"Ignored files and links are excluded.";
        if(offset>0)pager.append(button("Previous page",()=>{offset-=80;load();}));
        if(offset+80<data.total)pager.append(button("Next page",()=>{offset+=80;load();}));
      }catch(error){if(!dialog.open||id!==browseSeq)return;status.textContent=error.message;pager.append(button("Try again",load));}
    }
    load();
  }
  function checkStructure(){
    task(async()=>{
      checking=true;checkMessage="";redraw();
      try{
        const key=signature(),result=await api("structure",{policy:draft});
        lastCheck={key,matches:new Map(Object.entries(result.matches||{}))};
      }catch(error){lastCheck=null;checkMessage="Could not check the structure. "+error.message;throw error;}
      finally{checking=false;redraw();}
    });
  }
  $("structure-new-folder").onclick=()=>nameDialog("folder");$("structure-new-file").onclick=()=>nameDialog("file");
  $("structure-templates").onclick=templateDialog;
  $("structure-undo").onclick=()=>{$("undo-node").click();checkMessage="";redraw();};
  if(live){$("structure-check").onclick=checkStructure;$("structure-browse").onclick=browseDialog;}
  if(live)$("structure-test-all").onclick=()=>$("test-now").click();
  function openPattern(pattern){
    const entry=R.parse(pattern);if(!entry||!safeToSwitch())return;
    selectedPath=entry.path;reveal(entry.path);navigate("structure");rows.get(selectedPath)?.focus({preventScroll:true});
  }
  function linked(){if(location.hash==="#structure")navigate("structure");}
  window.addEventListener("hashchange",linked);
  // All page scripts finish binding controls before processing the deep link.
  if(location.hash==="#structure")queueMicrotask(linked);
  return {render:redraw,openPattern};
})();
