"use strict";

const $ = (id) => document.getElementById(id),
  copy = (x) => JSON.parse(JSON.stringify(x));
const original = copy(model.policy);
let draft = copy(original),
  tab = "overview",
  selected = -1,
  dirty = false;
const recs = new Map((model.recommendations || []).map((r) => [r.name, r]));
const descriptions = {
  standards: [
    "Engineering standards",
    "Set the intended behavior, enforcement severity, scopes and evidence patterns.",
  ],
  component_contracts: [
    "Component contracts",
    "Require files, prompts, tests, naming and isolation for every matching component.",
  ],
  validation_checks: [
    "Independent validation",
    "Specify the command argv, working directory and timeout. Execution requires an externally isolated runner.",
  ],
  layers: [
    "Architecture boundaries",
    "Define matching paths and allowed dependency direction.",
  ],
};
function el(tag, text, cls) {
  const node = document.createElement(tag);
  if (text !== undefined) node.textContent = text;
  if (cls) node.className = cls;
  return node;
}
function array(o, k) {
  return Array.isArray(o[k]) ? o[k] : [];
}
function notice(text, kind = "") {
  const n = $("notice");
  n.textContent = text;
  n.className = "notice" + (kind ? " " + kind : "");
}
function markDirty() {
  dirty = true;
  notice(
    "Unsaved editor changes. Apply this edit before switching or exporting.",
  );
  $("download").disabled = true; if($("save-now")) $("save-now").disabled=true;
}
function clearDirty() {
  dirty = false;
  $("download").disabled = false; if($("save-now")) $("save-now").disabled=false;
}
function safeToSwitch() {
  if (!dirty) return true;
  notice("Apply or discard your unsaved editor changes first.", "error");
  return false;
}
function checkShape(o) {
  if (
    !o ||
    typeof o !== "object" ||
    Array.isArray(o) ||
    o.version !== 1 ||
    typeof o.project !== "string"
  )
    throw new Error(
      "Expected a policy object with version 1 and project name.",
    );
  if(o.delivery_flow!==undefined && o.delivery_flow!==null){
    const f=o.delivery_flow, ids=new Set();
    if(!Array.isArray(f.nodes)||f.nodes.length<3||f.nodes.length>32)throw Error("A delivery flow needs 3 to 32 nodes.");
    for(const n of f.nodes){if(!n||typeof n.id!=="string"||!/^[a-z][a-z0-9_-]{0,47}$/.test(n.id)||ids.has(n.id))throw Error("Invalid or duplicate delivery node.");ids.add(n.id);}
    if(!ids.has(f.before_merge)||!ids.has(f.after_merge))throw Error("Each delivery route needs a start node.");
  }
  for (const k of [
    "standards",
    "component_contracts",
    "validation_checks",
    "layers",
  ]) {
    if (o[k] !== undefined && o[k] !== null && !Array.isArray(o[k]))
      throw new Error(k + " must be an array.");
    const ids = new Set();
    for (const item of array(o, k)) {
      const id = k === "layers" ? item?.name : item?.id;
      if (typeof id !== "string" || !id || ids.has(id))
        throw new Error("Missing or duplicate identifier in " + k + ": " + id);
      ids.add(id);
    }
  }
}
function renderSummary() {
  $("project").textContent = model.live?.project_policy?.project || original.project || "Project";
  for (const [id, k] of [
    ["standards", "standards"],
    ["components", "component_contracts"],
    ["checks", "validation_checks"],
    ["layers", "layers"],
  ])
    $("count-" + id).textContent = array(draft, k).length;
}
function mergePack(pack) {
  const next = copy(draft);
  if (pack.version !== 1) throw new Error("Unsupported rule pack version.");
  if (
    !next.analysis ||
    typeof next.analysis !== "object" ||
    Array.isArray(next.analysis)
  )
    next.analysis = {};
  for (const [a, b] of [
    ["languages", "languages"],
    ["python_roots", "python_roots"],
  ]) {
    if (array(pack, a).length)
      next.analysis[b] = [
        ...new Set([...array(next.analysis, b), ...array(pack, a)]),
      ];
  }
  if (pack.typescript_aliases) {
    const aliases = Object.assign(
      Object.create(null),
      next.analysis.typescript_aliases || {},
    );
    for (const [k, v] of Object.entries(pack.typescript_aliases)) {
      if (Object.hasOwn(aliases, k) && aliases[k] !== v)
        throw new Error("Conflicting TypeScript alias: " + k);
      aliases[k] = v;
    }
    next.analysis.typescript_aliases = aliases;
  }
  for (const k of [
    "standards",
    "component_contracts",
    "validation_checks",
    "layers",
    "file_rules",
    "text_rules",
    "new_text_rules",
  ])
    if (array(pack, k).length) {
      const old = array(next, k),
        field = k === "layers" ? "name" : "id",
        ids = new Set(old.map((v) => v[field]));
      for (const x of pack[k]) {
        if (ids.has(x[field]))
          throw new Error(
            "Rule already exists: " +
              x[field] +
              ". Edit the existing rule instead.",
          );
        ids.add(x[field]);
      }
      next[k] = [...old, ...copy(pack[k])];
    }
  for (const k of [
    "protected_paths",
    "dependency_files",
    "protected_test_paths",
    "required_paths",
    "require_layer_for",
  ])
    if (array(pack, k).length)
      next[k] = [...new Set([...array(next, k), ...pack[k]])];
  checkShape(next);
  draft = next;
}
function addPack(pack) {
  if (!safeToSwitch()) return;
  try {
    mergePack(pack);
    render();
    notice("Added " + pack.name + " to the draft.", "success");
  } catch (e) {
    notice(e.message, "error");
  }
}
function renderPacks() {
  const list = $("packs");
  list.replaceChildren();
  for (const pack of [...model.packs].sort(
    (a, b) =>
      Number(recs.has(b.name)) - Number(recs.has(a.name)) ||
      a.name.localeCompare(b.name),
  )) {
    if (
      !pack.name
        .toLowerCase()
        .includes($("pack-search").value.toLowerCase().trim())
    )
      continue;
    const block = el("div", undefined, "pack"),
      title = el("div", undefined, "pack-title"),
      name = el("code", pack.name),
      btn = el("button", "Add");
    btn.setAttribute("aria-label", "Add " + pack.name);
    btn.onclick = () => addPack(pack);
    title.append(name, btn);
    block.append(title);
    const rec = recs.get(pack.name);
    if (rec) {
      block.append(
        el("div", "Suggested · " + rec.evidence.join(" · "), "recommended"),
        el("p", rec.note, "muted small"),
      );
    } else {
      block.append(
        el("p", "Optional preset · review applicability", "muted small"),
      );
    }
    block.append(
      el(
        "div",
        [
          array(pack, "standards").length + " standards",
          array(pack, "component_contracts").length + " contracts",
          array(pack, "validation_checks").length + " checks",
        ].join(" · "),
        "small muted",
      ),
    );
    list.append(block);
  }
  if (!list.children.length)
    list.append(el("p", "No matching packs. Try another name.", "empty"));
}
const itemTabs = Object.keys(descriptions);
function navigate(next, index = -1) {
  if (!safeToSwitch()) return;
  tab = next;
  selected = index;
  $("rule-search").value = "";
  render();
  if (window.innerWidth <= 680) $("workspace").focus();
}
function render() {
  window.rememberDraft?.();
  renderSummary();
  window.refreshStudioBadges?.();
  for (const b of document.querySelectorAll("[data-tab]")) {
    if (b.dataset.tab === tab) b.setAttribute("aria-current", "page");
    else b.removeAttribute("aria-current");
  }
  const group = itemTabs.includes(tab) ? "item" : tab;
  if(["item","json","paths"].includes(group)) $("more-editors").open=true;
  for (const section of ["overview","rules","structure","workbench","guide","setup", "item", "paths", "packs", "json","composer","results","files","flow"])
    $(section + "-section").hidden = section !== group;
  if (tab === "overview" || tab === "rules" || tab === "guide") {window.renderGuideView?.(); return;}
  if (tab === "workbench") {window.studioWorkbench?.render();return;}
  if (tab === "structure") {window.structureEditor?.render();return;}
  if (tab === "composer") {renderGraph();return;}
  if (tab === "results") {renderResults();return;}
  if (tab === "flow") {renderFlow();return;}
  if (tab === "json") {
    $("raw").value = JSON.stringify(draft, null, 2);
    return;
  }
  if (tab === "paths") {
    renderPaths();
    return;
  }
  if (tab === "packs") {
    renderPacks();
    return;
  }
  if (!itemTabs.includes(tab)) return;
  $("section-title").textContent = descriptions[tab][0];
  $("section-help").textContent = descriptions[tab][1];
  $("add-item").textContent = {
    standards: "Add a standard",
    component_contracts: "Add a component",
    validation_checks: "Add a check",
    layers: "Add a layer",
  }[tab];
  renderList();
  renderEditor();
}
function renderList() {
  const list = $("items");
  list.replaceChildren();
  const entries = array(draft, tab),
    q = $("rule-search").value.trim().toLowerCase();
  entries.forEach((v, i) => {
    if (q && !JSON.stringify(v).toLowerCase().includes(q)) return;
    const b = el("button", undefined, "item");
    b.setAttribute("aria-current", String(i === selected));
    b.append(
      el("b", v.id || v.name || "(unnamed)"),
      el(
        "small",
        v.instruction ||
          v.description ||
          array(v, "roots").join(", ") ||
          array(v, "paths").join(", "),
      ),
    );
    b.onclick = () => {
      if (safeToSwitch()) {
        selected = i;
        render();
        $("edit-pane").setAttribute("tabindex", "-1");
        $("edit-pane").focus();
        notice("Editing " + (v.id || v.name));
      }
    };
    list.append(b);
  });
  if (!list.children.length)
    list.append(
      el(
        "p",
        entries.length
          ? "No matching rules."
          : "No items yet. Use the add button to create one.",
        "empty",
      ),
    );
}
function renderPaths() {
  const list = $("path-list");
  list.replaceChildren();
  for (const [key, name] of [
    ["required_paths", "Required files"],
    ["protected_paths", "Protected paths"],
  ]) {
    list.append(el("h3", name));
    array(draft, key).forEach((value, i) => {
      const row = el("div", undefined, "path-row"),
        remove = el("button", "Remove");
      remove.setAttribute("aria-label", "Remove " + value + " from " + name);
      remove.onclick = () => {
        if (window.confirm("Remove " + value + " from this draft?")) {
          draft[key].splice(i, 1);
          render();
          notice("Path removed from draft.");
        }
      };
      row.append(el("code", value), remove);
      list.append(row);
    });
    if (!array(draft, key).length)
      list.append(el("p", "None configured.", "muted small"));
  }
}
function renderEditor() {
  const pane = $("edit-pane");
  pane.replaceChildren();
  const v = array(draft, tab)[selected];
  if (!v) {
    pane.append(
      el(
        "p",
        "Select or add an item to edit its complete definition.",
        "muted",
      ),
    );
    return;
  }
  pane.append(el("h3", v.id || v.name));
  pane.append(actionButton("Open visual editor",()=>window.studioWorkbench.open(tab,selected),"primary"));
  const quickFields = {};
  const fields = {
    standards: [
      ["instruction", "Instruction"],
      ["reason", "Rationale"],
      [
        "severity",
        "Enforcement",
        ["error", "warning"].includes(v.severity)
          ? ["error", "warning"]
          : [v.severity],
      ],
      ["paths", "Files to check (one pattern per line)", "list"],
    ],
    component_contracts: [
      ["roots", "Component folders (one pattern per line)", "list"],
      ["severity", "Enforcement", ["error", "warning"]],
      ["forbidden_files", "Forbidden files (one per line)", "list"],
    ],
    validation_checks: [
      ["description", "What does this check verify?"],
      ["command", "Command (one argument per line)", "list"],
      ["working_directory", "Working directory (optional)"],
      ["timeout_seconds", "Time limit in seconds", "number"],
    ],
    layers: [
      ["paths", "Directory patterns (one per line)", "list"],
      ["may_import", "Allowed layers (one name per line)", "list"],
    ],
  }[tab];
  for (const [k, title, type] of fields) {
    const input = el(
        Array.isArray(type) ? "select" : type === "list" ? "textarea" : "input",
      ),
      label = el("label", title);
    input.id = "quick-" + k;
    label.htmlFor = input.id;
    if (Array.isArray(type)) {
      for (const value of type) {
        const o = el("option", value);
        o.value = value;
        input.append(o);
      }
    }
    if (type === "number") {
      input.type = "number";
      input.min = "1";
    }
    input.value =
      type === "list"
        ? array(v, k).join("\n")
        : (v[k] ?? (Array.isArray(type) ? type[0] : ""));
    quickFields[k] = input;
    pane.append(label, input);
  }
  pane.append(
    el(
      "p",
      "Apply your edits to keep them in this draft. Additional options are available below.",
      "muted small",
    ),
  );
  const label = el("label", "Full item JSON"),
    raw = el("textarea");
  label.htmlFor = "item-json";
  raw.id = "item-json";
  raw.className = "edit-json";
  raw.spellcheck = false;
  raw.value = JSON.stringify(v, null, 2);
  const advanced = el("details");
  advanced.open = false;
  advanced.append(el("summary", "Advanced definition (JSON)"), label, raw);
  pane.append(advanced);
  function quickToJSON() {
    try {
      const next = JSON.parse(raw.value);
      if (!next || typeof next !== "object" || Array.isArray(next))
        throw new Error("Invalid item object");
      for (const [k, i] of Object.entries(quickFields)) {
        if (i.tagName === "TEXTAREA") {
          const parts = i.value
            .split("\n")
            .map((s) => s.trim())
            .filter(Boolean);
          if (parts.length) next[k] = parts;
          else delete next[k];
        } else if (i.type === "number" && i.value) next[k] = Number(i.value);
        else if (i.value) next[k] = i.value;
        else delete next[k];
      }
      raw.value = JSON.stringify(next, null, 2);
      markDirty();
    } catch (e) {
      notice("Fix item JSON before using quick fields: " + e.message, "error");
    }
  }
  for (const i of Object.values(quickFields))
    i.addEventListener("input", quickToJSON);
  raw.addEventListener("input", () => {
    markDirty();
    for (const i of Object.values(quickFields)) i.disabled = true;
  });
  const actions = el("div", undefined, "actions");
  actions.style.marginTop = "10px";
  const save = el("button", "Apply edit", "primary"),
    discard = el("button", "Discard edit"),
    remove = el("button", "Remove from draft", "danger");
  save.onclick = () => {
    try {
      const item = JSON.parse(raw.value),
        next = copy(draft);
      next[tab][selected] = item;
      checkShape(next);
      draft = next;
      clearDirty();
      render();
      notice(
        "Edit applied to draft. CLI schema validation still required.",
        "success",
      );
    } catch (e) {
      notice(e.message, "error");
    }
  };
  discard.onclick = () => {
    clearDirty();
    render();
    notice("Unsaved edit discarded.", "success");
  };
  remove.onclick = () => {
    if (!safeToSwitch()) return;
    if (!window.confirm("Remove this rule from the unapproved draft?")) return;
    draft[tab].splice(selected, 1);
    selected = -1;
    render();
    notice(
      "Rule removed from draft. Review policy-diff before approval.",
      "success",
    );
  };
  actions.append(save, discard, remove);
  pane.append(actions);
}
$("source").textContent =
  "Source: " +
  model.source +
  (model.policy_sha256 ? " · SHA-256 " + model.policy_sha256 : "");
$("stack").textContent =
  "Detected: " +
  Object.entries(model.inventory.languages || {})
    .map(([k, v]) => k + " (" + v + ")")
    .join(" · ") +
  (model.inventory.frameworks?.length
    ? " · " + model.inventory.frameworks.join(", ")
    : "");
$("footer").textContent =
  "GoGuardian v" +
  model.version +
  (model.live ? " · Connected to this project on your machine." : " · Portable editor · No network or repository writes.");
for (const b of document.querySelectorAll("[data-tab]"))
  b.onclick = () =>
    navigate(b.dataset.tab, array(draft, b.dataset.tab).length ? 0 : -1);
$("add-item").onclick = () =>
  openWizard(
    { standards: 2, component_contracts: 4, validation_checks: 5, layers: 6 }[
      tab
    ],
  );
$("raw").addEventListener("input", markDirty);
$("apply-json").onclick = () => {
  try {
    const next = JSON.parse($("raw").value);
    checkShape(next);
    draft = next;
    clearDirty();
    render();
    notice(
      "JSON applied to draft. Run CLI validation for all schema and cross-rule constraints.",
      "success",
    );
  } catch (e) {
    notice(e.message, "error");
  }
};
$("discard-json").onclick = () => {
  clearDirty();
  render();
  notice("Unsaved JSON edit discarded.", "success");
};
$("reset").onclick = () => {
  if (!window.confirm("Reset all edits to the initial draft?")) return;
  draft = copy(original);
  clearDirty();
  selected = -1;
  render();
  notice("Draft reset.", "success");
};
$("download").onclick = () => {
  if (!safeToSwitch()) return;
  try {
    checkShape(draft);
    const blob = new Blob([JSON.stringify(draft, null, 2) + "\n"], {
        type: "application/json",
      }),
      url = URL.createObjectURL(blob),
      a = el("a");
    a.href = url;
    a.download = "draft.guardgo.json";
    document.body.append(a);
    a.click();
    exportedDraft = JSON.stringify(draft);
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 2000);
    notice(
      "Draft export requested. Run guardgo validate-policy before adoption.",
      "success",
    );
  } catch (e) {
    notice(e.message, "error");
  }
};
let exportedDraft = JSON.stringify(original);
window.addEventListener("beforeunload", (e) => {
  if (dirty || JSON.stringify(draft) !== exportedDraft) {
    e.preventDefault();
    e.returnValue = "";
  }
});
render();
const wizard = $("wizard"),
  glyphs = ["▤", "◇", "¶", "⊘", "⊞", "✓", "▱"];
let activeRecipe = 0;
function openWizard(i) {
  if (!safeToSwitch()) return;
  activeRecipe = i;
  const r = model.recipes[i],
    fields = $("wizard-fields");
  $("wizard-title").textContent = r.title;
  $("wizard-help").textContent = r.description;
  $("wizard-error").textContent = "";
  fields.replaceChildren();
  for (const f of r.fields) {
    const input = el(f.options ? "select" : "input");
    input.id = "wizard-" + f.key;
    const label = el("label", f.label);
    label.htmlFor = input.id;
    if (f.options) {
      for (const x of f.options) {
        input.append(el("option", x));
      }
    }
    input.value = f.value;
    input.required = !f.optional;
    fields.append(label, input);
  }
  wizard.showModal();
  fields.querySelector("input,select").focus();
}
function guidedPack(r, prefix = "wizard-") {
  const values = Object.fromEntries(
    r.fields.map((f) => [f.key, $(prefix + f.key).value.trim()]),
  );
  for (const f of r.fields) {
    if (!f.optional && !values[f.key]) throw Error(f.label + " is required.");
  }
  for (const k of ["path", "scope", "root", "file"]) {
    const v = values[k];
    if (
      v &&
      (v.startsWith("/") ||
        v.includes("\\") ||
        v.split("/").some((s) => s === ".." || s === "." || !s))
    )
      throw Error("Enter a path inside this project, for example docs/guide.md.");
  }
  const split = (v) =>
    (v || "")
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
  const ids = new Set(
    ["standards", "component_contracts", "validation_checks"].flatMap((k) =>
      array(draft, k).map((x) => x.id),
    ),
  );
  let n = 1;
  do {
    values.id = r.section === "standards" ? "STD.CUSTOM_" + n : "custom-" + n;
    n++;
  } while (ids.has(values.id));
  values.command = [values.program, ...split(values.args)];
  values.importsList = split(values.imports);
  values.modulePattern =
    "^" + (values.module || "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "$";
  const expand = (v) =>
    typeof v === "string" && v.startsWith("@")
      ? values[v.slice(1)]
      : Array.isArray(v)
        ? v.map(expand)
        : v && typeof v === "object"
          ? Object.fromEntries(
              Object.entries(v).map(([k, x]) => [k, expand(x)]),
            )
          : v;
  return { ...expand(r.pack), version: 1, name: r.title };
}
$("wizard-form").onsubmit = (e) => {
  e.preventDefault();
  const r = model.recipes[activeRecipe];
  try {
    mergePack(guidedPack(r));
    wizard.close();
    navigate(
      ["required_paths", "protected_paths"].includes(r.section)
        ? "paths"
        : r.section,
      array(draft, r.section).length - 1,
    );
    if (window.fromComposer) { window.fromComposer=false; graphGroup=r.section; graphIndex=array(draft,r.section).length-1; navigate("composer"); }
    notice(r.title + " added to your draft.", "success");
  } catch (err) {
    $("wizard-error").textContent = err.message;
  }
};
for (const id of ["cancel-wizard", "close-wizard"])
  $(id).onclick = () => wizard.close();
for (const [i, r] of model.recipes.entries()) {
  const b = el("button", undefined, "recipe"),
    body = el("span"),
    icon = el("span", glyphs[i], "glyph"),
    arrow = el("span", "↗", "arrow");
  icon.setAttribute("aria-hidden", "true");
  arrow.setAttribute("aria-hidden", "true");
  body.append(el("strong", r.title), el("small", r.description));
  b.append(icon, body, arrow);
  b.onclick = () => openWizard(i);
  $("recipes").append(b);
}
for (const b of document.querySelectorAll("[data-recipe]"))
  b.onclick = () => openWizard(Number(b.dataset.recipe));
$("rule-search").oninput = renderList;
$("pack-search").oninput = renderPacks;
$("pack-total").textContent = model.packs.length;
