"use strict";

window.studioWorkbench = (() => {
  const { cards, groups, byId } = studioCatalog,
    { get, put, B } = wbFields;
  let rowPage = 0,
    colPage = 0;
  let group = "start",
    current = "",
    q = "",
    edit = null,
    stepError = "",
    committing = false;
  const dialog = $("wb-dialog"),
    detail = $("wb-detail");
  const starts = [
    "tree",
    "file_rules",
    "layers",
    "quality",
    "standards",
    "validation_checks",
    "flow",
    "explore",
    "models",
  ];
  const list = (c) => get(draft, c.path) || [];
  const readable = (v) =>
    Array.isArray(v)
      ? v.map((x) => (typeof x === "object" ? x.id || x.kind : x)).join(", ")
      : typeof v === "object" && v !== null
        ? Object.entries(v)
            .map(([k, x]) => k + " → " + x)
            .join(", ")
        : typeof v === "boolean"
          ? v
            ? "On"
            : "Off"
          : String(v ?? "");
  const configured = (c) =>
    c.path
      ? list(c).length
      : c.fields
        ? c.fields.filter((f) => meaningful(get(draft, f.key))).length
        : 0;
  const name = (v) =>
    v.description ||
    v.instruction ||
    v.message ||
    v.name ||
    v.symbol ||
    v.import ||
    v.language ||
    v.rule ||
    v.id;
  const desc = (v) =>
    [
      v.id,
      v.roots?.join(", "),
      v.paths?.join(", "),
      v.command?.join(" "),
      v.reason,
      v.path,
    ]
      .filter(Boolean)
      .join(" · ");
  function search(c) {
    return [
      c.title,
      c.desc,
      c.mode,
      c.id,
      groups.find((g) => g[0] === c.group)?.[1],
      ...(c.fields || []).map((f) => f.label),
      ...(c.actions || []),
    ]
      .join(" ")
      .toLowerCase();
  }
  function title(s) {
    $("wb-title").textContent = s;
  }
  function home(g = "start") {
    if (!safeToSwitch()) return;
    group = g;
    current = "";
    q = "";
    $("wb-search").value = "";
    navigate("workbench");
  }
  function open(id, idx, seed) {
    if (!safeToSwitch()) return;
    const c = byId[id];
    if (!c) return;
    if (c.tab) {
      navigate(c.tab);
      return;
    }
    if (current !== id) {
      rowPage = 0;
      colPage = 0;
    }
    current = id;
    stepError = "";
    navigate("workbench");
    if (idx !== undefined) begin(c, idx, seed);
    else $("wb-title").focus({ preventScroll: true });
  }
  function gallery() {
    const nav = $("wb-groups"),
      root = $("wb-cards");
    nav.replaceChildren();
    root.replaceChildren();
    for (const [id, l] of [
      ["start", "Start here"],
      ...groups,
      ["all", "Show all"],
    ]) {
      const b = B(l, () => {
        group = id;
        q = "";
        $("wb-search").value = "";
        gallery();
      });
      b.setAttribute("aria-pressed", String(!q && group === id));
      nav.append(b);
    }
    const items = q
      ? cards.filter((c) => search(c).includes(q))
      : group === "start"
        ? starts.map((id) => byId[id])
        : cards.filter((c) => group === "all" || c.group === group);
    $("wb-count").textContent = q
      ? items.length + " matching capabilities"
      : group === "start"
        ? "Common starting points. Choose a goal above to see more."
        : items.length + " capabilities";
    for (const c of items) {
      const b = B("", () => open(c.id), "wb-card");
      b.dataset.capability = c.id;
      const top = el("span", undefined, "wb-card-head"),
        n = configured(c);
      top.append(
        el("small", n ? n + " in draft" : c.mode, "wb-tag"),
        el("span", "↗", "wb-arrow"),
      );
      b.append(top, el("strong", c.title), el("small", c.desc));
      root.append(b);
    }
    if (!items.length)
      root.append(
        el(
          "p",
          "No match. Try a shorter word, or choose a goal above.",
          "empty",
        ),
      );
  }
  function preview(c, v) {
    const paths = (v.paths || []).join(", ") || "the chosen files",
      limits = v.quality || {},
      ana = v.analysis || {},
      go = v.go || {};
    switch (c.id) {
      case "layers":
        return (
          (v.name || "This layer") +
          " covers " +
          ((v.paths || []).join(", ") || "the folders you choose") +
          ". It may import " +
          (v.may_import?.join(", ") || "only itself") +
          "."
        );
      case "file_rules":
        return (
          "Check the names of files matching " +
          paths +
          ". A mismatch reports “" +
          (v.message || "your message") +
          "”."
        );
      case "text_rules":
      case "new_text_rules":
        return (
          "Look for " +
          (v.regex || "your text") +
          " in " +
          paths +
          (c.id === "new_text_rules" ? " during a Git comparison." : ".")
        );
      case "component_contracts":
        return (
          "For each " +
          (v.roots?.join(" or ") || "matching folder") +
          ", check " +
          (v.required
            ?.map((r) => r.any_of?.join(" or "))
            .filter(Boolean)
            .join(", ") || "the selected requirements") +
          "."
        );
      case "validation_checks":
        return (
          "An independent runner must run " +
          ((v.command || []).map(wbTools.quote).join(" ") ||
            "the selected command") +
          ". Studio shows it as pending."
        );
      case "standards":
        return (
          (v.severity === "advisory"
            ? "Show as guidance"
            : v.severity === "acceptance"
              ? "Require test evidence"
              : "Check matching source code") +
          " · " +
          (v.instruction || "Your instruction")
        );
      case "exceptions":
        return (
          "Waive only " +
          (v.rule || "one finding") +
          " in " +
          (v.path || "its exact file") +
          " until " +
          (v.expires || "the date you select") +
          "."
        );
      case "quality":
        return (
          [
            [limits.max_file_lines, " lines per file"],
            [limits.max_function_lines, " lines per function"],
            [limits.max_complexity, " complexity"],
          ]
            .filter((x) => x[0] > 0)
            .map((x) => x.join(""))
            .join(" · ") || "All size and complexity limits are off."
        );
      case "analysis":
        return (
          "Analyze " +
          (ana.languages?.join(", ") || "no selected source languages") +
          ". " +
          (ana.forbid_cycles
            ? "Cycles are reported."
            : "Cycle detection is off.")
        );
      case "go":
        return (
          Object.keys(go).filter((k) => go[k] === true).length +
          " Go safeguards enabled."
        );
      case "project":
        return (
          "Reports will use the project name “" +
          (v.project || "your name") +
          "”."
        );
      case "file-scope":
        return (
          (v.protected_paths?.length || 0) +
          " protected paths · " +
          (v.protected_test_paths?.length || 0) +
          " test patterns · " +
          (v.dependency_files?.length || 0) +
          " dependency patterns · " +
          (v.ignore?.length || 0) +
          " ignored patterns."
        );
      case "plugins":
        return (
          "Use " +
          (v.language || "a custom parser") +
          " for " +
          (v.extensions?.join(", ") || "the selected extensions") +
          " in the trusted CLI."
        );
      default:
        return (
          "Flag " +
          (v.import || v.symbol || "the selected dependency") +
          " in " +
          paths +
          ". " +
          (v.reason || "")
        );
    }
  }
  function alertMsg(t) {
    stepError = t;
    const local = $("wb-detail-error");
    if (local) local.textContent = t;
    notice(t, "error");
  }
  async function commit(next, message) {
    if (committing) throw Error("A change is already being checked.");
    committing = true;
    const before = JSON.stringify(draft);
    try {
      checkShape(next);
      if (live)
        await api("import", {
          name: "draft.json",
          content: JSON.stringify(next),
        });
      if (JSON.stringify(draft) !== before)
        throw Error(
          "The draft changed while checking this edit. Open it again.",
        );
      draft = next;
      stepError = "";
      render();
      notice(message, "success");
    } finally {
      committing = false;
    }
  }
  async function remove(c, i) {
    if (!safeToSwitch()) return;
    const old = list(c)[i],
      n = name(old);
    if (
      c.id === "validation_checks" &&
      array(draft, "standards").some((s) => s.requires_checks?.includes(old.id))
    )
      return alertMsg(
        "A standard uses this test. Edit its Independent checks to pass before removing the test.",
      );
    if (
      c.id === "layers" &&
      array(draft, "layers").some(
        (s) => s !== old && s.may_import?.includes(old.name),
      )
    )
      return alertMsg(
        "Other layers can import this one. Turn off those connections in the grid first.",
      );
    if (!confirm("Remove “" + n + "” from the draft?")) return;
    const next = copy(draft);
    get(next, c.path).splice(i, 1);
    try {
      await commit(
        next,
        "Removed from this draft. Undo can restore the change.",
      );
    } catch (e) {
      alertMsg(e.message);
    }
  }
  function matrix(c) {
    const layers = list(c);
    if (!layers.length) return;
    const box = el("div", undefined, "wb-matrix-wrap"),
      table = el("table", undefined, "wb-matrix");
    table.append(el("caption", "May the row layer import the column layer?"));
    const size = 8,
      last = Math.floor((layers.length - 1) / size);
    rowPage = Math.min(rowPage, last);
    colPage = Math.min(colPage, last);
    if (last) {
      const nav = el("div", undefined, "wb-actions");
      for (const [which, pg] of [
        ["Rows", rowPage],
        ["Columns", colPage],
      ]) {
        nav.append(
          el(
            "small",
            which +
              " " +
              (pg * size + 1) +
              "–" +
              Math.min(layers.length, (pg + 1) * size) +
              " of " +
              layers.length,
          ),
        );
        for (const delta of [-1, 1]) {
          const next = pg + delta,
            b = B(
              (delta < 0 ? "Previous " : "Next ") + which.toLowerCase(),
              () => {
                if (which === "Rows") rowPage = next;
                else colPage = next;
                renderDetail(c);
              },
            );
          b.disabled = next < 0 || next > last;
          nav.append(b);
        }
      }
      detail.append(nav);
    }
    const rows = layers.slice(rowPage * size, (rowPage + 1) * size),
      columns = layers.slice(colPage * size, (colPage + 1) * size);
    const head = el("thead"),
      tr = el("tr");
    tr.append(el("th", "From ↓ / To →"));
    for (const l of columns) {
      const th = el("th", l.name);
      th.scope = "col";
      tr.append(th);
    }
    head.append(tr);
    table.append(head);
    const body = el("tbody");
    for (const [index, l] of rows.entries()) {
      const i = rowPage * size + index;
      const row = el("tr"),
        th = el("th", l.name);
      th.scope = "row";
      row.append(th);
      for (const to of columns) {
        const td = el("td");
        if (l === to) {
          td.append(el("span", "Self"));
        } else {
          const on = (l.may_import || []).includes(to.name);
          const btn = B(on ? "✓ Yes" : "No", async () => {
            if (committing) return;
            const next = copy(draft),
              v = next.layers[i];
            v.may_import = on
              ? (v.may_import || []).filter((s) => s !== to.name)
              : [...(v.may_import || []), to.name];
            btn.disabled = true;
            try {
              await commit(
                next,
                l.name +
                  (on ? " can no longer import " : " can now import ") +
                  to.name +
                  " in the draft.",
              );
              detail.querySelectorAll(".wb-matrix button").forEach((b) => {
                if (
                  b.getAttribute("aria-label") ===
                  btn.getAttribute("aria-label")
                )
                  b.focus({ preventScroll: true });
              });
            } catch (e) {
              alertMsg(e.message);
              btn.disabled = false;
            }
          });
          btn.setAttribute("aria-label", l.name + " may import " + to.name);
          btn.setAttribute("aria-pressed", String(on));
          td.append(btn);
        }
        row.append(td);
      }
      body.append(row);
    }
    table.append(body);
    box.append(table);
    detail.append(box);
  }
  const quick = {
    quality: [
      [
        "Start with warnings",
        (o) => {
          for (const [k, v] of Object.entries({
            max_file_lines: 350,
            max_function_lines: 60,
            max_complexity: 12,
            severity: "warning",
            paths: ["**"],
          }))
            put(o, "quality." + k, v);
        },
      ],
    ],
    validation_checks: [
      [
        "Go tests",
        (o) =>
          Object.assign(o, {
            description: "Run Go tests.",
            command: ["go", "test", "./..."],
          }),
      ],
      [
        "Python tests",
        (o) =>
          Object.assign(o, {
            description: "Run Python tests.",
            command: ["python3", "-m", "pytest"],
          }),
      ],
      [
        "npm tests",
        (o) =>
          Object.assign(o, {
            description: "Run npm tests.",
            command: ["npm", "test"],
          }),
      ],
    ],
    standards: [
      ["Team guidance", (o) => Object.assign(o, { severity: "advisory" })],
      [
        "Block an import",
        (o) =>
          Object.assign(o, {
            severity: "error",
            language: "go",
            paths: ["**/*.go"],
            forbid: [{ kind: "import", module_regex: "^log$" }],
            instruction: "Use the project logger.",
            reason: "Keep logging consistent.",
          }),
      ],
    ],
    component_contracts: [
      [
        "README in each feature",
        (o) =>
          Object.assign(o, {
            roots: ["src/features/*"],
            required: [
              { id: "readme", any_of: ["README.md"], non_empty: true },
            ],
          }),
      ],
      [
        "Tests in each package",
        (o) =>
          Object.assign(o, {
            roots: ["packages/*"],
            required: [
              {
                id: "tests",
                any_of: ["tests/**", "**/*.test.ts"],
                non_empty: true,
              },
            ],
          }),
      ],
    ],
    layers: [
      [
        "Domain layer",
        (o) => Object.assign(o, { name: "domain", paths: ["src/domain/**"] }),
      ],
      [
        "Application layer",
        (o) => Object.assign(o, { name: "application", paths: ["src/app/**"] }),
      ],
    ],
  };
  function unused(c, seed) {
    const v = copy(seed),
      key = v.id ? "id" : v.name ? "name" : null;
    if (key) {
      let i = 2;
      const all = c.path.endsWith("_rules")
        ? [
            ...array(draft, "file_rules"),
            ...array(draft, "text_rules"),
            ...array(draft, "new_text_rules"),
          ]
        : list(c);
      const base = v[key];
      while (all.some((r) => r[key] === v[key]))
        v[key] =
          base +
          (base.startsWith("CUSTOM.") || base.startsWith("STD.") ? "_" : "-") +
          i++;
    }
    return v;
  }
  function close(force = false) {
    if (!edit || edit.busy) return;
    if (
      !force &&
      edit.changed &&
      !confirm("Discard the changes in this editor?")
    )
      return;
    edit = null;
    dialog.close();
    $("wb-error").textContent = "";
  }
  function begin(c, i = -1, data) {
    if (!safeToSwitch()) return;
    const v = c.path
      ? i < 0
        ? unused(c, data || c.seed)
        : copy(list(c)[i])
      : copy(draft);
    const detected = model.inventory.languages || {},
      langs = [
        ["go", "Go"],
        ["python", "Python"],
        ["typescript", "TypeScript"],
      ]
        .filter(
          ([k, l]) =>
            detected[l] || (k === "typescript" && detected.JavaScript),
        )
        .map(([k]) => k);
    edit = {
      card: c,
      i,
      obj: v,
      changed: false,
      busy: false,
      setup: {
        languages: langs,
        module: model.inventory.go_modules?.[0]?.name || "",
      },
    };
    $("wb-dialog-title").textContent = c.path
      ? (i < 0 ? "Add " : "Edit ") + c.single
      : "Edit " + c.title.toLowerCase();
    $("wb-dialog-intro").textContent = c.desc + " Changes go into your draft.";
    $("wb-error").textContent = "";
    drawForm();
    dialog.showModal();
    dialog
      .querySelector(
        "#wb-fields input:not([type=hidden]),#wb-fields select,#wb-fields button",
      )
      ?.focus({ preventScroll: true });
  }
  function drawForm() {
    const root = $("wb-fields"),
      e = edit,
      c = e.card;
    root.replaceChildren();
    if (quick[c.id] && (c.path ? e.i < 0 : true)) {
      const line = el("div", undefined, "wb-presets");
      line.append(el("small", "Starting points"));
      for (const [label, fn] of quick[c.id])
        line.append(
          B(label, () => {
            if (
              e.changed &&
              !confirm("Use these starting values for this edit?")
            )
              return;
            fn(e.obj);
            e.changed = true;
            drawForm();
          }),
        );
      root.append(line);
    }
    if (c.id === "standards")
      root.append(
        el(
          "p",
          "A static standard enables its chosen built-in language when you keep it.",
          "small muted",
        ),
      );
    if (c.id === "exceptions" && e.i < 0) {
      const findings = (scan?.report?.diagnostics || []).filter(canExcept);
      if (findings.length) {
        const picker = el("select");
        picker.id = "wb-finding";
        const lbl = el("label", "Use a test finding");
        lbl.htmlFor = picker.id;
        wbFields.opts(
          picker,
          [
            ["", "Choose a finding"],
            ...findings.map((d, i) => [
              String(i),
              d.rule + " · " + d.path + " · " + d.message,
            ]),
          ],
          "",
        );
        picker.onchange = () => {
          if (picker.value !== "") {
            const f = findings[Number(picker.value)];
            Object.assign(e.obj, {
              rule: f.rule,
              path: f.path,
              fingerprint: f.fingerprint,
            });
            e.changed = true;
            drawForm();
          }
        };
        root.append(lbl, picker);
      } else
        root.append(
          el(
            "p",
            "Test the draft first to pick a finding automatically. You can also enter the details from an existing report.",
            "wb-scenario",
          ),
        );
    }
    const common = c.fields.filter((f) => !f.more);
    let core = common,
      advanced = [];
    if (c.id === "component_contracts") {
      core = common.slice(0, 4);
      advanced = common.slice(4);
    }
    if (c.id === "analysis") {
      core = common.slice(0, 4);
      advanced = common.slice(4);
    }
    const sample = el("div", undefined, "wb-scenario");
    sample.id = "wb-edit-preview";
    const caption = el("small", "What this will do"),
      value = el("strong", preview(c, e.obj));
    sample.append(caption, value);
    root.append(sample);
    const needs = () =>
      c.id === "analysis-imports" ||
      (c.id === "component_contracts" && e.obj.isolate_imports) ||
      (c.id === "layers" && !draft.go_module);
    const goNeeds = () =>
      c.id === "go" && e.obj.go?.forbid_cycles && !draft.go_module;
    const hasAnalysis = !!(
      draft.analysis?.languages?.length || draft.analysis?.plugins?.length
    );
    const setup = el("fieldset", undefined, "wb-fieldset");
    setup.append(el("legend", "Enable the checker for this rule"));
    root.append(setup);
    const chooseLang = el("div"),
      langHelp = el(
        "p",
        "Choose the languages used by these files. Keeping this edit also enables the selected parsers.",
        "small muted",
      );
    chooseLang.append(langHelp);
    for (const [key, name] of [
      ["go", "Go"],
      ["python", "Python"],
      ["typescript", "TypeScript / JavaScript"],
    ]) {
      const label = el("label", undefined, "wb-check"),
        input = el("input");
      input.type = "checkbox";
      input.checked = e.setup.languages.includes(key);
      input.onchange = () => {
        e.setup.languages = input.checked
          ? [...new Set([...e.setup.languages, key])]
          : e.setup.languages.filter((x) => x !== key);
        e.changed = true;
      };
      label.append(input, document.createTextNode(name));
      chooseLang.append(label);
    }
    const moduleBox = el("div", undefined, "wb-field"),
      moduleInput = el("input"),
      ml = el("label", "Go module path (from go.mod)");
    moduleInput.id = "wb-needed-module";
    ml.htmlFor = moduleInput.id;
    moduleInput.value = e.setup.module;
    moduleInput.oninput = () => {
      e.changed = true;
      e.setup.module = moduleInput.value.trim();
    };
    moduleBox.append(ml, moduleInput);
    setup.append(chooseLang, moduleBox);
    function refreshSetup() {
      chooseLang.hidden = !needs() || hasAnalysis;
      moduleBox.hidden =
        (!goNeeds() && c.id !== "layers") ||
        !!draft.go_module ||
        (c.id === "layers" && hasAnalysis);
      setup.hidden = chooseLang.hidden && moduleBox.hidden;
    }
    refreshSetup();
    e.applySetup = (next) => {
      if (!chooseLang.hidden && e.setup.languages.length) {
        next.analysis ||= {};
        next.analysis.languages = e.setup.languages;
      }
      if (!moduleBox.hidden && e.setup.module) next.go_module = e.setup.module;
      if (
        !chooseLang.hidden &&
        !(c.id === "layers" && next.go_module) &&
        !e.setup.languages.length
      )
        throw Error("Choose at least one source language for this rule.");
      if (goNeeds() && !next.go_module)
        throw Error(
          "Enter the module name from go.mod to check Go import cycles.",
        );
    };
    const ctx = {
      component: c.id === "component_contracts" ? e.obj : null,
      changed: () => {
        e.changed = true;
        value.textContent = preview(c, e.obj);
        refreshSetup();
      },
      services: { error: (t) => ($("wb-error").textContent = t) },
    };
    const flush = [wbFields.mount(root, core, e.obj, ctx)];
    if (advanced.length) {
      const d = el("details"),
        box = el("div");
      d.append(
        el(
          "summary",
          c.id === "analysis"
            ? "Duplicate checks and import resolution"
            : "Naming, content and isolation",
        ),
        box,
      );
      root.append(d);
      flush.push(wbFields.mount(box, advanced, e.obj, ctx));
    }
    flush.push(
      wbFields.mount(
        root,
        c.fields.filter((f) => f.more),
        e.obj,
        ctx,
      ),
    );
    e.flush = () => flush.forEach((f) => f());
  }
  function canExcept(d) {
    return (
      d.fingerprint &&
      !d.suppressed &&
      d.rule !== "GOV.PROTECTED" &&
      !d.rule.startsWith("SYS.") &&
      d.path &&
      !/[*?\[]/.test(d.path)
    );
  }
  function validateItem(c, v, next, i) {
    if (c.path) {
      const old = i < 0 ? null : list(c)[i],
        k = c.id === "layers" ? "name" : "id";
      if (v[k] && list(c).some((o, j) => j !== i && o[k] === v[k]))
        throw Error(
          "That " +
            (k === "id" ? "identifier" : "name") +
            " is already in use.",
        );
      if (c.id === "layers" && (!v.name?.trim() || !v.paths?.length))
        throw Error("Give the layer a name and at least one folder.");
      if (
        c.id === "validation_checks" &&
        (!v.description?.trim() || !v.command?.[0]?.trim())
      )
        throw Error("Add a description and a program to run.");
      if (
        c.id === "exceptions" &&
        (!v.reason?.trim() ||
          !v.expires ||
          !canExcept({
            rule: v.rule || "SYS.",
            path: v.path,
            fingerprint: v.fingerprint,
          }) ||
          !/^[a-f0-9]{64}$/.test(v.fingerprint))
      )
        throw Error(
          "Choose an eligible finding, give a reason and select an expiry date.",
        );
      if (c.id === "layers" || c.id === "validation_checks") {
        const source = c.id === "layers" ? "layers" : "standards",
          field = c.id === "layers" ? "may_import" : "requires_checks";
        if (old && old[k] !== v[k] && c.id === "layers" && v.may_import)
          v.may_import = v.may_import.map((x) => (x === old[k] ? v[k] : x));
        if (old && old[k] !== v[k])
          for (const entry of array(next, source))
            if (entry[field])
              entry[field] = entry[field].map((x) => (x === old[k] ? v[k] : x));
        if (
          c.id === "layers" &&
          !next.go_module &&
          !next.analysis?.languages?.length &&
          !next.analysis?.plugins?.length
        ) {
          const detected = model.inventory.go_modules?.[0]?.name;
          if (detected) next.go_module = detected;
          else
            throw Error(
              "Set a Go module in Project identity or select a source language in Language analysis before adding layers.",
            );
        }
      }
      if (c.id === "standards") {
        if (!v.instruction?.trim() || !v.reason?.trim())
          throw Error("Write an instruction and the reason it matters.");
        if (["error", "warning"].includes(v.severity)) {
          v.language ||= "go";
          if (!v.paths?.length)
            throw Error("Choose which files this standard checks.");
          if (![v.forbid, v.require_any, v.require_all].some((a) => a?.length))
            throw Error("Add at least one required or forbidden condition.");
          if (["go", "python", "typescript"].includes(v.language)) {
            next.analysis ||= {};
            next.analysis.languages = [
              ...new Set([...(next.analysis.languages || []), v.language]),
            ];
          }
        } else {
          if (v.severity === "acceptance" && !v.requires_checks?.length)
            throw Error(
              "Select at least one independent test for this standard.",
            );
          const keys = [
            "forbid",
            "require_any",
            "require_all",
            "when_any",
            "require_scope",
            ...(v.severity === "advisory" ? ["requires_checks"] : []),
          ];
          if (
            keys.some((k) => meaningful(v[k])) &&
            !confirm(
              "This mode does not use the existing static conditions or incompatible test connections. Remove those conditions from this standard?",
            )
          )
            throw Error("Choose the original mode to keep its conditions.");
          for (const k of keys) delete v[k];
        }
      }
    }
  }
  async function submit(event) {
    event.preventDefault();
    const e = edit;
    if (!e || e.busy) return;
    const submit = $("wb-submit"),
      form = $("wb-form");
    $("wb-error").textContent = "";
    try {
      e.flush();
      const c = e.card,
        next = copy(draft),
        v = copy(e.obj);
      e.applySetup(next);
      validateItem(c, v, next, e.i);
      if (c.path) {
        const vals = [...(get(next, c.path) || [])];
        if (e.i < 0) vals.push(v);
        else vals[e.i] = v;
        put(next, c.path, vals);
      } else {
        for (const f of c.fields) {
          const a = get(v, f.key),
            b = get(next, f.key);
          if (JSON.stringify(a) !== JSON.stringify(b)) put(next, f.key, a);
        }
      }
      e.busy = true;
      form.inert = true;
      submit.textContent = "Checking…";
      await commit(next, c.title + " updated in the draft.");
      e.busy = false;
      close(true);
    } catch (error) {
      e.busy = false;
      $("wb-error").textContent = error.message;
      $("wb-error").scrollIntoView({ block: "nearest" });
    } finally {
      form.inert = false;
      submit.textContent = "Keep in draft";
    }
  }
  function renderDetail(c) {
    detail.replaceChildren();
    if (c.actions) {
      wbTools.render(detail, c);
      return;
    }
    const buttons = el("div", undefined, "wb-actions");
    buttons.append(
      B(
        c.path ? "Add " + c.single : "Edit settings",
        () => begin(c),
        "primary",
      ),
    );
    if (live)
      buttons.append(
        B(c.mode === "Git changes" ? "Try Git comparison" : "Test draft", () =>
          c.mode === "Git changes"
            ? (open("review"), wbTools.choose("git-check"))
            : $("test-now").click(),
        ),
      );
    else buttons.append(B("Download draft", () => $("download").click()));
    const undo = B("Undo last change", () => $("undo-node").click());
    undo.disabled = !history.length;
    buttons.append(undo);
    detail.append(buttons);
    const err = el("p", stepError, "field-error");
    err.id = "wb-detail-error";
    err.setAttribute("role", "alert");
    detail.append(err);
    if (c.id === "layers") matrix(c);
    if (c.path) {
      const values = list(c),
        head = el(
          "h3",
          values.length
            ? "In your draft · " + values.length
            : "No " + c.title.toLowerCase() + " configured yet",
        );
      detail.append(head);
      if (!values.length)
        detail.append(
          el(
            "p",
            "Use Add " +
              c.single +
              " to try one. You can test the result before making it active.",
            "wb-scenario",
          ),
        );
      values.forEach((v, i) => {
        const row = el("article", undefined, "wb-row"),
          body = el("div"),
          actions = el("div", undefined, "actions");
        body.append(el("strong", name(v)), el("small", desc(v)));
        actions.append(
          B("Edit", () => begin(c, i)),
          B("Remove", () => remove(c, i), "text-btn"),
        );
        row.append(body, actions);
        detail.append(row);
      });
    } else {
      const grid = el("div", undefined, "wb-settings");
      for (const f of c.fields) {
        const val = get(draft, f.key),
          box = el("article", undefined, "wb-setting");
        box.append(
          el("small", f.label),
          el(
            "strong",
            readable(val) ||
              (f.type === "toggle" || f.type === "number" ? "Off" : "None set"),
          ),
        );
        grid.append(box);
      }
      detail.append(grid);
    }
  }
  function renderView() {
    const c = byId[current];
    $("wb-home").hidden = !!c;
    detail.hidden = !c;
    $("wb-back").hidden = !c;
    title(c ? c.title : "What do you want to do?");
    $("wb-intro").textContent = c
      ? c.desc
      : "Choose a goal or search in your own words. Each editor shows what is in your draft and lets you try a change.";
    if (c) renderDetail(c);
    else gallery();
  }
  $("wb-back").onclick = () => {
    current = "";
    renderView();
    $("wb-search").focus({ preventScroll: true });
  };
  $("wb-search").oninput = (e) => {
    q = e.target.value.trim().toLowerCase();
    gallery();
  };
  $("wb-form").onsubmit = submit;
  $("wb-discard").onclick = $("wb-cancel").onclick = () => close();
  dialog.addEventListener("cancel", (e) => {
    e.preventDefault();
    close();
  });
  window.addEventListener("beforeunload", (e) => {
    if (edit?.changed) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
  function linked() {
    if (location.hash === "#workbench") home();
  }
  window.addEventListener("hashchange", linked);
  if (location.hash === "#workbench") queueMicrotask(linked);
  return {
    home,
    open,
    render: renderView,
    canExcept,
    fromFinding: (d) =>
      open("exceptions", -1, {
        rule: d.rule,
        path: d.path,
        fingerprint: d.fingerprint,
      }),
  };
})();
