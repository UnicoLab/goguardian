"use strict";

// The server supplies the effective project policy separately from the opened
// draft. A saved draft can contain completely different rules.
let activePolicy = live ? live.project_policy : original;
let savedEditor = JSON.stringify(original), inventorySource = "active";
let guide = {step:1, choice:0, subject:"", kept:"", values:{}};
const guideChoices = [
  ["Require a file", "Report a missing file, such as a README.", "Studio checks whether the file exists on disk."],
  ["Protect an important file", "Flag edits to files such as a release workflow.", "This rule compares Git changes. A Studio file scan cannot prove that a protected file was unchanged."],
  ["Write a team guideline", "Give contributors a written instruction to follow.", "Guidance is shown to people and agents. It does not fail a file scan."],
  ["Block an unwanted import", "Catch code that imports a library your team avoids.", "Studio can find matching imports in supported source files."],
  ["Require a file in each component", "For example, require a README in every feature folder.", "Studio checks the folders that match your pattern."],
  ["Require an external test", "Record a command such as go test ./... that must pass.", "Studio lists the command as pending. Run it separately in a trusted environment."],
  ["Set a code boundary", "Decide which parts of your code may import each other.", "Studio checks supported imports against the layers you define."]
];
const textValues = xs => (xs || []).join(", ");
const quantity = (n,word) => n+" "+word+(n===1?"":"s");
const asList = (o,k) => Array.isArray(o?.[k]) ? o[k] : [];
const meaningful = v => v !== null && v !== undefined && v !== false && v !== "" && v !== 0 &&
  (Array.isArray(v) ? v.length > 0 : typeof v !== "object" || Object.values(v).some(meaningful));
function ruleInventory(p) {
  const rows=[];
  if(!p) return rows;
  const row=(group,title,detail,mode)=>rows.push({group,title,detail,mode});
  const file="Project files", git="Git changes", code="Code and architecture", team="Team checks";
  for(const path of asList(p,"required_paths")) row(file,"Require "+path,"Reports a finding if this path is missing.","File scan");
  for(const path of asList(p,"protected_paths")) row(git,"Protect "+path,"Flags changes to this path during a Git comparison.","Git comparison");
  for(const path of asList(p,"protected_test_paths")) row(git,"Protect existing tests in "+path,"Checks changes against earlier versions of these tests.","Git comparison");
  for(const path of asList(p,"dependency_files")) row(git,"Review changes to "+path,"Flags changes to this dependency manifest or lockfile.","Git comparison");
  for(const x of asList(p,"layers")) row(code,"Limit imports from "+x.name,(textValues(x.paths)||"This layer")+" may import "+(textValues(x.may_import)||"no other project layer")+".","File scan");
  for(const path of asList(p,"require_layer_for")) row(code,"Assign a layer to "+path,"Packages matching this path need a declared architecture layer.","File scan");
  for(const x of asList(p,"component_contracts")) row(file,"Check each "+x.id+" component",[textValues(x.roots),...asList(x,"required").map(v=>"Require "+textValues(v.any_of))].filter(Boolean).join(" · "),"Component checks");
  for(const x of asList(p,"standards")) row(team,x.instruction||x.id,[x.id,textValues(x.paths),x.reason].filter(Boolean).join(" · "),x.severity==="advisory"?"Guidance":x.severity==="acceptance"?"Independent evidence":x.severity||"Standard");
  for(const x of asList(p,"validation_checks")) row(team,x.description||x.id,(x.command||[]).join(" ")+" · Runs separately from Studio.","External test");
  for(const [k,how] of [["file_rules","Filename"],["text_rules","File content"],["new_text_rules","Added text"]]) {
    for(const x of asList(p,k)) row(file,x.message||x.id,[x.id,textValues(x.paths),x.regex||x.name_regex].filter(Boolean).join(" · "),how);
  }
  const go=p.go||{}, analysis=p.analysis||{}, quality=p.quality||{};
  for(const [key,title,mode] of [
    ["forbid_cgo","Block use of cgo","File scan"],["protect_existing_tests","Protect existing Go tests","Git comparison"],
    ["forbid_test_skips","Flag skipped Go tests","Git changes"],["forbid_new_suppressions","Flag new suppression comments","Git changes"],
    ["forbid_cycles","Prevent Go import cycles","File scan"]]) if(go[key]) row(code,title,"Applies to matching Go source files.",mode);
  for(const path of asList(go,"require_package_tests")) row(code,"Require Go package tests in "+path,"Matching packages must include test files.","File scan");
  for(const [obj,key,label,field] of [[go,"forbidden_imports","Block Go import","import"],[go,"forbidden_calls","Block Go call","symbol"],[analysis,"forbidden_imports","Block import","import"]]) {
    for(const x of asList(obj,key)) row(code,label+" "+x[field],[textValues(x.paths)||"Project-wide",x.reason].filter(Boolean).join(" · "),"File scan");
  }
  for(const [key,title] of [["forbid_cycles","Prevent import cycles"],["forbid_dynamic_imports","Flag dynamic imports"],["require_resolved_local_imports","Require local imports to resolve"]])
    if(analysis[key]) row(code,title,"Uses the configured language analysis.","File scan");
  for(const [key,title] of [["max_file_lines","File length"],["max_function_lines","Function length"],["max_complexity","Function complexity"]])
    if(quality[key]>0) row(code,title+" limit of "+quality[key],textValues(quality.paths)||"Applies to supported source files.",quality.severity||"Quality check");
  if(analysis.duplicate_min_nodes>0) row(code,"Look for similar code","Minimum syntax tree size of "+analysis.duplicate_min_nodes+" nodes.","Duplicate analysis");
  if(p.delivery_flow) row("Agent delivery","Custom delivery decisions",asList(p.delivery_flow,"nodes").map(x=>x.label||x.id).join(" → "),"Delivery check");
  return rows;
}
function activeLabel() {
  if(!live) return "Portable copy";
  if(live.policy_error) return "Project policy needs repair";
  return revisions.active ? "Saved project rules" : "Automatic starter rules";
}
function activeHelp(){
  if(!live) return "These rules came with this file. This copy cannot read the rules on your computer.";
  if(live.policy_error) return "The saved project policy could not be read. Checks using it will fail until it is repaired. "+live.policy_error;
  return revisions.active ? "These are the rules saved in .guardgo.json for local project checks." :
    "There is no saved project policy yet. GoGuardian uses these starter rules for a local check.";
}
window.refreshStudioBadges=()=>{
  $("policy-badge").textContent=activeLabel();
  const changed=JSON.stringify(draft)!==savedEditor;
  $("draft-badge").textContent=changed?"Edited draft":!live?"Edits stay in this browser":revisions.draft?"Draft saved on disk":"No separate saved draft";
  $("project").textContent=activePolicy?.project||original.project||"Project";
  $("mobile-destination").value=tab;
  if(live){
    const ready=revisions.active&&!live.policy_error;
    $("workflow-status").textContent=live.workflow==="present"?"The workflow file exists locally. Studio cannot verify its status on GitHub.":live.workflow==="missing"?(ready?"Ready to add the project workflow. Other workflows may already run checks.":"First use your draft as the project policy above. Then you can add the workflow."):"Studio could not read the local workflow file.";
    $("install-ci").disabled=!ready||live.workflow!=="missing";
  }
};
window.onStudioSaved=(applied)=>{
  savedEditor=JSON.stringify(draft);
  if(applied){activePolicy=copy(draft);live.policy_error="";}
  if(tab==="guide") guide.kept=applied?"active":"saved";
};
function quickButton(id,cb){$(id).onclick=cb;}
function showRules(source="active"){inventorySource=source;$("inventory-filter").value="";navigate("rules");}
function openGuide(choice=0){
  if(!safeToSwitch())return;
  guide={step:1,choice,subject:"",kept:"",values:{}};
  navigate("guide");
}
quickButton("home-guide",()=>openGuide());quickButton("rules-guide",()=>openGuide());
quickButton("home-rules",()=>showRules());
if(live)quickButton("home-test",()=>$("test-now").click());
quickButton("source-active",()=>{inventorySource="active";renderInventory();});
quickButton("source-draft",()=>{inventorySource="draft";renderInventory();});
$("inventory-filter").oninput=renderInventory;
function renderHome(){
  const rules=ruleInventory(activePolicy);
  $("home-policy-state").textContent=activeLabel();
  $("home-rule-count").textContent=live?.policy_error?"Project policy needs attention":rules.length+" configured "+(rules.length===1?"rule":"rules");
  const list=$("home-rule-preview");list.replaceChildren();
  for(const x of rules.slice(0,3)){
    const li=el("li",x.title+" ");li.append(el("small",x.mode,"preview-mode"));list.append(li);
  }
  if(!rules.length) list.append(el("li",live?.policy_error?"Open the details to see what needs fixing.":"Start by choosing one thing to check."));
  const goals=$("home-goals");goals.replaceChildren();
  const workflow=live?.workflow==="present"?"A workflow file is present locally. GitHub settings are checked separately.":
    live?.workflow==="missing"?"Add the project workflow to check future pull requests.":"See how a GitHub Actions workflow runs the checks.";
  for(const [title,subtitle,fn] of [
    ["Protect important files","Flag edits to a workflow or policy during a Git comparison.",()=>openGuide(1)],
    ["Set code boundaries","Describe which parts of the code may depend on each other.",()=>openGuide(6)],
    ["Check an agent’s delivery","Try a missing commit or pull request and see where a delivery would stop.",()=>navigate("flow")],
    ["Check pull requests",workflow,()=>{navigate("files");$("ci-setup").focus();}],
    ["Use an existing rule set","Browse presets for the tools found in your project.",()=>navigate("packs")],
    ["Browse every rule template","Explore files, code, tests and team guidelines.",()=>navigate("setup")]
  ]){
    const b=actionButton("",fn,"goal-card");const titleEl=el("strong",title);b.append(titleEl,el("small",subtitle),el("span","→","goal-arrow"));goals.append(b);
  }
}
function renderInventory(){
  const active=inventorySource==="active", p=active?activePolicy:draft, rows=ruleInventory(p);
  $("inventory-title").textContent=active?(live?"Rules in use now":"Rules in this copy"):"Rules in your draft";
  $("source-active").setAttribute("aria-pressed",String(active));$("source-draft").setAttribute("aria-pressed",String(!active));
  $("inventory-help").textContent=active?activeHelp():"These are the editable rules in this session. Saving a draft keeps it for later. Applying it changes the rules used by the project.";
  const query=$("inventory-filter").value.trim().toLowerCase(),visible=rows.filter(x=>Object.values(x).join(" ").toLowerCase().includes(query));
  $("inventory-count").textContent=query?visible.length+" of "+rows.length+" rules match":rows.length+" configured "+(rows.length===1?"rule":"rules");
  const body=$("rule-inventory");body.replaceChildren();
  if(!visible.length) body.append(el("p",query?"No matching rules. Try a filename or a shorter word.":"No configured rules are available in this view.","empty"));
  for(const group of new Set(visible.map(x=>x.group))){
    const box=el("details",undefined,"inventory-group"), groupRows=visible.filter(x=>x.group===group);
    const summary=el("summary",group+" · "+groupRows.length);
    box.open=!!query||visible.length<=12||body.childElementCount===0;
    box.append(summary);
    for(const x of groupRows){const a=el("article",undefined,"inventory-row");a.append(el("strong",x.title),el("small",x.mode,"mode-pill"),el("p",x.detail));box.append(a);}
    body.append(box);
  }
  const settings=$("inventory-settings");settings.replaceChildren();
  if(!p)return;
  for(const [name,value] of [["Ignored paths",textValues(p.ignore)],["Languages",textValues(p.analysis?.languages)],["Go module",p.go_module],["Exceptions",asList(p,"exceptions").map(x=>x.rule+" · "+x.path+" · "+x.reason).join(" / ")]])
    if(meaningful(value)) settings.append(el("p",name+" · "+value));
  settings.append(el("p",p.delivery_flow?"This policy includes a custom delivery flow.":"The built-in delivery flow is available when you run a delivery check."));
  const raw=el("details"),sum=el("summary","See the complete configuration");raw.append(sum,el("pre",JSON.stringify(p,null,2)));settings.append(raw);
}
function stepTo(step){
  guide.step=step; guide.error="";
  navigate("guide");
  requestAnimationFrame(()=>$("guide-heading")?.focus({preventScroll:true}));
}
function advanceBtn(label,handler,primary=false){
  return actionButton(label,handler,primary?"primary":"");
}
function goalForm(root){
  const form=el("form",undefined,"guide-form"), select=el("select"), fields=el("div");
  select.id="guide-choice";
  const label=el("label","What should this rule do?");label.htmlFor=select.id;
  for(const [i,[name]] of guideChoices.entries()){const o=el("option",name);o.value=String(i);select.append(o);}
  select.value=String(guide.choice);
  const example=el("p",undefined,"guide-example");
  const err=el("p",undefined,"field-error");err.id="guide-error";err.setAttribute("role","alert");
  function showFields(){
    const recipe=model.recipes[guide.choice];fields.replaceChildren();
    example.textContent=guideChoices[guide.choice][1]+" "+guideChoices[guide.choice][2];
    for(const f of recipe.fields){
      const input=el(f.options?"select":"input");input.id="guide-field-"+f.key;
      const lbl=el("label",f.label+(f.optional?" (optional)":""));lbl.htmlFor=input.id;
      if(f.options)for(const v of f.options)input.append(el("option",v));
      input.value=guide.values[f.key]??(guide.choice===0&&f.key==="path"?"CONTRIBUTING.md":f.value);
      input.required=!f.optional;input.oninput=()=>{guide.values[f.key]=input.value;err.textContent="";};
      fields.append(lbl,input);
    }
    if(guide.choice===6 && !draft.go_module && !asList(draft.analysis,"languages").length && !asList(draft.analysis,"plugins").length){
      const lang=el("select");lang.id="guide-language";lang.required=true;
      const label=el("label","Which language should Studio inspect?");label.htmlFor=lang.id;
      for(const [v,title] of [["","Choose the language used in this project"],["go","Go"],["python","Python"],["typescript","JavaScript or TypeScript"]]){
        const o=el("option",title);o.value=v;lang.append(o);
      }
      lang.value=guide.values.language||"";lang.onchange=()=>{guide.values.language=lang.value;};
      fields.append(label,lang);
    }
  }
  select.onchange=()=>{guide.choice=Number(select.value);guide.values={};err.textContent="";showFields();};
  showFields();
  const next=el("button","Continue to test →","primary");next.type="submit";next.id="guide-continue";
  const actions=el("div",undefined,"actions");actions.append(next,advanceBtn("Use my existing draft",()=>{guide.subject="Your current draft";stepTo(2);}));
  form.append(label,select,example,fields,err,actions);
  form.onsubmit=e=>{
    e.preventDefault();
    try{
      const r=model.recipes[guide.choice],title=guideChoices[guide.choice][0];
      const pack=guidedPack(r,"guide-field-");
      if($("guide-language"))pack.languages=[$("guide-language").value];
      if(guide.choice===6){
        const known=new Set(asList(draft,"layers").map(v=>v.name).concat(pack.layers[0].name));
        if(pack.layers[0].may_import.some(v=>!known.has(v)))throw Error("Choose a layer that already exists, or leave allowed layers empty for now.");
      }
      const existing=guide.choice<=1&&asList(draft,r.section).includes($("guide-field-path").value.trim());
      mergePack(pack);
      const value=($("guide-field-path")||$("guide-field-name")||$("guide-field-root"))?.value.trim();
      guide.subject=title+(value?" · "+value:"");guide.kept="";
      stepTo(2);notice(existing?"This rule was already in the draft. You can test it now.":"Ready to try the draft. Your project rules are unchanged.");
    }catch(error){err.textContent=error.message;}
  };
  root.append(form);
}
function guideTest(){
  task(async()=>{
    guide.error="";guide.kept="";
    const progress=$("guide-progress");if(progress)progress.textContent="Checking the project files…";
    try{
      scan=await api("test",{policy:draft,compare:false});tested=JSON.stringify(draft);
      $("results-count").textContent=String(asList(scan.report,"diagnostics").length);
      stepTo(3);notice("Test finished. Your project rules are unchanged.","success");
    }catch(error){guide.error=error.message;throw error;}
  });
}
function displayResult(root){
  if(!scan || tested!==JSON.stringify(draft)){
    root.append(el("p","This draft has changed since its last test. Test it again to see current results.","guide-example"));
    return false;
  }
  const rep=scan.report, box=el("div",undefined,"guide-result");
  const outcome=scan.complete===false?"The scan was incomplete":rep.errors||rep.warnings?"The scan found something to review":"The file scan passed";
  box.append(el("strong",outcome),el("p",[quantity(rep.files,"file")+" checked",quantity(rep.errors,"error"),quantity(rep.warnings,"warning")].join(" · ")));
  for(const d of asList(rep,"diagnostics").slice(0,3)){
    const row=el("div",undefined,"result-sample");row.append(el("code",d.path||d.rule),el("p",d.message));if(d.hint)row.append(el("small",d.hint));box.append(row);
  }
  const pending=asList(rep,"pending_validation_checks");
  if(pending.length)box.append(el("p","Still needs independent evidence · "+pending.join(", ")));
  box.append(advanceBtn("See all test results",()=>navigate("results")));
  root.append(box);return true;
}
function renderGuide(){
  const root=$("guide-content");root.replaceChildren();
  for(const [i,li] of document.querySelectorAll(".guide-steps li").entries()){
    li.classList.toggle("step-done",i+1<guide.step);
    if(i+1===guide.step)li.setAttribute("aria-current","step");else li.removeAttribute("aria-current");
  }
  const heading=el("h3",["Choose one thing to check","Try the draft","Decide what to keep"][guide.step-1]);heading.id="guide-heading";heading.tabIndex=-1;
  root.append(el("div","Step "+guide.step+" of 3","eyebrow"),heading);
  if(guide.step===1){goalForm(root);return;}
  root.append(el("p",guide.subject||"Your current draft","guide-subject"));
  const actions=el("div",undefined,"actions");
  if(guide.step===2){
    if(live){
      root.append(el("p","Studio reads this project’s files and shows what the draft finds. Running a test leaves your policy unchanged."));
      if(guide.subject!=="Your current draft")root.append(el("p",guideChoices[guide.choice][2],"guide-example"));
      if(asList(draft.analysis,"plugins").length){
        root.append(el("p","This draft uses an executable analysis plugin. Run its checks in a trusted environment. You can still save the draft from the top bar.","guide-example"));
      }else actions.append(advanceBtn("Run test",guideTest,true));
    }else{
      root.append(el("p","This portable editor has no access to your project files. You can download your draft and test it in local Studio."));
      actions.append(advanceBtn("Continue to download",()=>stepTo(3),true));
    }
    const progress=el("p",guide.error||"","field-error");progress.id="guide-progress";progress.setAttribute("role","status");root.append(progress);
    actions.append(advanceBtn("Choose another rule",()=>stepTo(1)));
  }else if(live){
    const fresh=displayResult(root);
    root.append(el("p",guide.kept==="active"?"These rules are now active for local project checks.":guide.kept==="saved"?"Draft saved. The project still uses its previous rules.":"Save a draft to return to it later. Use it for this project when you want future checks to follow it.","guide-example"));
    if(fresh){
      actions.append(advanceBtn("Save draft for later",()=>$("save-now").click(),true),advanceBtn("Use for this project",()=>$("adopt").click()));
    }
    actions.append(advanceBtn("Test again",guideTest),advanceBtn("Back to overview",()=>navigate("overview")));
  }else{
    root.append(el("p","Download the JSON draft. In your own project, open Studio and use Save, import & CI to load it and run a test."));
    actions.append(advanceBtn("Download draft",()=>$("download").click(),true),advanceBtn("Back to overview",()=>navigate("overview")));
  }
  root.append(actions);
}
window.renderGuideView=()=>{
  if(tab==="overview")renderHome();
  else if(tab==="rules")renderInventory();
  else if(tab==="guide")renderGuide();
};
for(const b of document.querySelectorAll("#sections [data-tab]")){
  const o=el("option",b.firstChild.textContent.trim());o.value=b.dataset.tab;$("mobile-destination").append(o);
}
$("mobile-destination").onchange=e=>{navigate(e.target.value);e.target.value=tab;};
render();
