"use strict";

const wbTools = (() => {
  const { B, opts } = wbFields;
  const defs = {},
    val = (key, label, value = "", extra = {}) => ({
      key,
      label,
      value,
      ...extra,
    }),
    sel = (key, label, options, value) => val(key, label, value, { options });
  const file = (label = "Project file", value = "") =>
      val("file", label, value, { pick: "file", required: true }),
    query = (label = "What are you looking for?") =>
      val("query", label, "", { required: true });
  const head = val("head", "Candidate commit", "HEAD", { required: true }),
    base = val("base", "Comparison base", "HEAD", { required: true });
  const ref = val("trust", "Approved policy commit", "", { required: true }),
    pinnedBase = { ...base, value: "" },
    pinnedHead = { ...head, value: "" };
  const task = val("task", "Approved task path", ".guardgo/tasks/change.json", {
    required: true,
  });
  const key = val("key", "Private key file outside this project", "", {
    required: true,
    help: "Enter only its path. Keep the key itself out of Studio.",
  });
  const fmt = sel(
    "mode",
    "Report format",
    [
      ["html", "Interactive HTML"],
      ["markdown", "Markdown"],
      ["json", "JSON"],
      ["sarif", "SARIF"],
    ],
    "html",
  );
  const providers = [
    ["openai", "OpenAI-compatible / oMLX"],
    ["ollama", "Ollama"],
  ];
  const provider = sel("provider", "Local service", providers, "openai"),
    endpoint = val("endpoint", "Local API base", "http://127.0.0.1:8000/v1");
  const auth = val("api_key", "API key (optional)", "", {
    type: "password",
    when: (v) => v.provider === "openai",
    help: "Used only for the selected local server in this session. Keep keys out of project files and terminal commands.",
  });
  const modelPick = val("model", "Model on this server", "", {
    model: true,
    required: true,
  });
  const minimum = val("minimum", "Minimum syntax nodes", 30, {
    type: "number",
    required: true,
  });
  const arg =
    (...xs) =>
    (v) =>
      xs.flatMap((x) =>
        typeof x === "function"
          ? x(v)
          : typeof x === "string" && x.startsWith("@")
            ? [v[x.slice(1)]]
            : [x],
      );
  const flag = (k, opt) => (v) => (v[k] ? [opt, String(v[k])] : []);
  function add(id, title, info, fields, command, liveAction = false) {
    defs[id] = { id, title, info, fields, command, liveAction };
  }
  function op(id, title, info, fields = [], command = arg(id)) {
    add(id, title, info, fields, command, true);
  }
  function cli(id, title, info, fields = [], command = arg(id)) {
    add(id, title, info, fields, command);
  }
  const mf = arg("--provider", "@provider", flag("endpoint", "--endpoint")),
    ml = arg(mf, "--model", "@model");
  op(
    "inventory",
    "See languages and folders",
    "Read a fresh inventory of this project.",
    [],
    arg("inspect"),
  );
  op(
    "doctor",
    "Check tool readiness",
    "See which parsers and external test programs are available.",
  );
  op(
    "templates",
    "Suggest a project layout",
    "Review suggestions based on the folders, files and imports in the project.",
  );
  op(
    "index",
    "Browse indexed symbols",
    "See functions, classes and other symbols from enabled or detected languages.",
  );
  op(
    "map",
    "View import connections",
    "See the source and destination of each import.",
    [],
    arg("map", "--format", "json"),
  );
  op(
    "scaffold",
    "Preview a component blueprint",
    "See the files a component needs before creating it.",
    [
      sel("query", "Component rule", () =>
        array(draft, "component_contracts").map((x) => [x.id, x.id]),
      ),
      file("Proposed component folder", "src/features/catalog"),
    ],
    arg("scaffold", "--contract", "@query", "--component", "@file"),
  );
  defs.scaffold.fields[1].pick = "directory";
  op(
    "explain",
    "Explain a configured rule",
    "Pick a rule by name to see what it requires.",
    [
      sel("query", "Rule", () =>
        [
          "standards",
          "component_contracts",
          "validation_checks",
          "file_rules",
          "text_rules",
          "new_text_rules",
        ].flatMap((k) => array(draft, k).map((x) => [x.id, x.id])),
      ),
    ],
    arg("explain", "--rule", "@query"),
  );
  op(
    "standards",
    "Read contributor guidance",
    "Generate project instructions from the current draft.",
    [val("file", "Limit to one file (optional)", "", { pick: "file" })],
    arg("standards", flag("file", "--file")),
  );
  op(
    "validation-plan",
    "List independent test obligations",
    "Review the commands a trusted runner will need to execute.",
  );
  op(
    "advise",
    "Preview the model prompt",
    "Read the discovery metadata used for advice. This action makes no model call.",
  );
  op(
    "plan",
    "Plan a change",
    "Find reusable symbols, related files, protected paths and test obligations.",
    [query("Describe the change")],
    arg("plan", "--query", "@query"),
  );
  op(
    "similar",
    "Find reusable code",
    "Search symbol names and paths locally.",
    [query()],
    arg("similar", "--query", "@query"),
  );
  op(
    "impact",
    "Find affected files",
    "Find files that depend directly or indirectly on the selected file.",
    [file()],
    arg("impact", "--file", "@file"),
  );
  op(
    "duplicates",
    "Find similar functions",
    "Look for structurally similar code using the built-in analyzer.",
    [minimum],
    arg("duplicates", "--min-nodes", "@minimum"),
  );
  op(
    "models",
    "List local models",
    "Contacts only the selected loopback model server. No source or project metadata is sent.",
    [provider, endpoint, auth],
    arg("models", mf),
  );
  op(
    "brain",
    "Ask for architecture advice",
    "Sends bounded project metadata to the selected local model when you click Run. Suggestions always need review.",
    [provider, endpoint, auth, modelPick],
    arg("brain", ml),
  );
  op(
    "semantic",
    "Search with an embedding model",
    "Sends your query, symbol names and paths to the selected local model.",
    [provider, endpoint, auth, modelPick, query()],
    arg("similar", ml, "--query", "@query", "--limit", "24"),
  );
  op(
    "semantic-duplicates",
    "Compare code with an embedding model",
    "Compares bounded function bodies on the selected local server. Explicit permission is required for every run.",
    [
      provider,
      endpoint,
      auth,
      modelPick,
      minimum,
      val(
        "include_code",
        "Allow sending bounded code snippets for this run",
        false,
        { type: "checkbox", required: true },
      ),
    ],
    arg("duplicates", ml, "--min-nodes", "@minimum", "--limit", "24", (v) =>
      v.include_code ? ["--include-code"] : [],
    ),
  );
  op(
    "git-check",
    "Check changed files",
    "Use the draft rules to compare Git revisions. The terminal command uses your saved draft.",
    [
      sel(
        "mode",
        "What should be checked?",
        [
          ["worktree", "Files currently on disk"],
          ["staged", "Staged files"],
          ["commit", "An exact commit"],
        ],
        "worktree",
      ),
      base,
      { ...head, when: (v) => v.mode === "commit" },
    ],
    arg(
      "check",
      "--config",
      ".guardgo/local/draft.json",
      "--base",
      "@base",
      (v) =>
        v.mode === "staged"
          ? ["--staged"]
          : v.mode === "commit"
            ? ["--head", v.head]
            : [],
    ),
  );
  op(
    "policy-diff",
    "Review policy changes",
    "Compare your draft with the active project rules, section by section.",
  );
  op(
    "simulate",
    "Compare policies on a commit",
    "Check the same committed files using each policy. Both sides use static analysis.",
    [head],
    arg("simulate", "--head", "@head"),
  );
  op(
    "report",
    "Create a report to download",
    "Check the working files with the draft and download a report with an automatic name.",
    [fmt],
    arg("report", "--draft", "--static-only", "--format", "@mode"),
  );
  op(
    "rule-lab",
    "Test a fixture plan",
    "Run a saved plan against its example folders. Each case lists the rule findings you expect.",
    [file("Fixture plan in this project", "examples/rule-lab/manifest.json")],
    arg(
      "rule-lab",
      "--manifest",
      "@file",
      "--config",
      ".guardgo/local/draft.json",
    ),
  );
  cli(
    "baseline",
    "Record existing eligible findings",
    "Review the generated baseline before committing it.",
  );
  cli(
    "delivery",
    "Verify agent delivery",
    "Run in a Git checkout with access to the matching GitHub pull request. Checks real commits, pull requests and policy results.",
    [
      sel(
        "phase",
        "When to check",
        [
          ["before", "Before merge"],
          ["after", "After merge"],
        ],
        "before",
      ),
      val("pr", "Pull request number (optional)", "", { type: "number" }),
      head,
    ],
    arg("delivery", "--phase", "@phase", flag("pr", "--pr"), "--head", "@head"),
  );
  cli(
    "preflight",
    "Check an intended edit",
    "Check the target path against an approved policy before editing.",
    [ref, file()],
    arg("preflight", "--policy-ref", "@trust", "--file", "@file"),
  );
  cli(
    "pre-edit-hook",
    "Prepare the pre-edit hook",
    "Your agent sends its edit event on standard input. Configure this command in the agent host.",
    [ref],
    arg("pre-edit-hook", "--policy-ref", "@trust"),
  );
  cli(
    "agent-hook",
    "Prepare the post-edit hook",
    "Configure this command in your agent host. The host supplies the working directory in its event.",
  );
  cli(
    "mcp",
    "Connect a read-only agent service",
    "Configure this command as an MCP stdio server in the agent host.",
    [ref, pinnedBase],
    arg("mcp", "--policy-ref", "@trust", "--base", "@base"),
  );
  cli(
    "run-checks",
    "Prepare independent test execution",
    "Run only inside a disposable isolated runner without credentials. It writes the receipt to standard output.",
    [ref, pinnedBase, pinnedHead],
    arg(
      "run-checks",
      "--isolated-runner",
      "--policy-ref",
      "@trust",
      "--base",
      "@base",
      "--head",
      "@head",
    ),
  );
  cli(
    "accept",
    "Verify signed task evidence",
    "Check the approved scope, architecture rules and independent evidence against exact revisions.",
    [
      ref,
      pinnedBase,
      pinnedHead,
      task,
      val("evidence", "Signed evidence file (if required)", "evidence.json"),
    ],
    arg(
      "accept",
      "--policy-ref",
      "@trust",
      "--base",
      "@base",
      "--head",
      "@head",
      "--task",
      "@task",
      flag("evidence", "--evidence"),
    ),
  );
  cli(
    "keygen",
    "Create a signing key",
    "Run in your secure signing environment. Only share the public key.",
    [key],
    arg("keygen", "--key", "@key"),
  );
  cli(
    "attest",
    "Sign independent test results",
    "Sign only results produced independently for this exact task, base and candidate.",
    [
      ref,
      pinnedBase,
      pinnedHead,
      task,
      val("results", "Independent runner receipt", "receipt.json", {
        required: true,
      }),
      key,
    ],
    arg(
      "attest",
      "--policy-ref",
      "@trust",
      "--base",
      "@base",
      "--head",
      "@head",
      "--task",
      "@task",
      "--results",
      "@results",
      "--key",
      "@key",
    ),
  );
  for (const [id, title, k] of [
    [
      "release-verify",
      "Verify release artifacts",
      val("key", "Pinned public key path", "", { required: true }),
    ],
    ["release-sign", "Sign a release manifest", key],
  ])
    cli(
      id,
      title,
      id === "release-sign"
        ? "Generate the signature in your secure signing environment."
        : "Check the pinned signature and the listed release files.",
      [k, val("dir", "Artifact folder", "dist", { required: true })],
      arg(id, "--key", "@key", "--dir", "@dir"),
    );
  cli(
    "onboard",
    "Discover a starter policy",
    "Review an onboarding proposal based on the current directory.",
  );
  cli(
    "propose",
    "Propose project defaults",
    "Print a proposed policy to review before adopting it.",
  );
  cli(
    "setup",
    "Set up local project checks",
    "Run inside the project where the checker should work.",
  );
  cli(
    "ci",
    "Install CI for pull requests",
    "Create the reviewed workflow locally, then commit it with your policy.",
  );
  cli(
    "init",
    "Create an initial policy",
    "Create a starter policy in a project that does not already have one.",
    [],
    arg("init", "--auto"),
  );
  cli(
    "tui",
    "Open the terminal interface",
    "Work through the terminal using your keyboard.",
  );
  cli(
    "studio",
    "Open a local Studio",
    "Open the current project in your browser.",
    [],
    arg("studio", "--open"),
  );
  cli(
    "import",
    "Import a policy file",
    "Load JSON or YAML as a project draft.",
    [file("Policy file", "team.yaml")],
    arg("import", "--", "@file"),
  );
  cli(
    "apply",
    "Use the saved draft as project policy",
    "Review the draft first. Applying replaces the active policy and keeps a backup.",
  );
  cli(
    "validate-policy",
    "Validate a policy file",
    "Check the schema and every cross-rule reference.",
    [file("Policy file", ".guardgo.json")],
    arg("validate-policy", "--config", "@file"),
  );
  cli(
    "packs",
    "List rule packs",
    "List built-in language and framework packs.",
  );
  const pack = sel("pack", "Built-in pack", () =>
    model.packs.map((x) => [x.name, x.name]),
  );
  cli(
    "pack",
    "Export a rule pack",
    "Print a reusable rule pack.",
    [pack],
    arg("pack", "--name", "@pack"),
  );
  cli(
    "compose",
    "Combine a policy and a pack",
    "Print the proposed combination for review.",
    [file("Base policy", ".guardgo.json"), pack],
    arg("compose", "--config", "@file", (v) => ["--pack", "builtin:" + v.pack]),
  );
  cli(
    "review",
    "Review a check in the terminal",
    "Render a review for the saved project policy.",
    [fmt],
    arg("review", "--format", "@mode"),
  );
  cli(
    "version",
    "Show the installed version",
    "Print the full version, including any local preview suffix.",
  );
  cli(
    "help",
    "Browse the complete command reference",
    "Show all commands and what they do.",
    [],
    arg("help", "all"),
  );
  const artifacts = new Map(),
    artifactDirty = new Set();
  window.addEventListener("beforeunload", (e) => {
    if (artifactDirty.size) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
  const builders = {
    "task-builder": "Design an agent task",
    "fixture-builder": "Design a fixture plan",
  };
  let active = "",
    currentCard = "",
    formVersion = 0,
    session = 0,
    lastDraw = null;
  const secrets = new Map(),
    modelIDs = new Map(),
    connection = {
      provider: "openai",
      endpoint: "http://127.0.0.1:8000/v1",
      model: "",
    };
  const cacheKey = (v) => v.provider + " " + v.endpoint;
  const quote = (s) => {
    s = String(s);
    return /^[a-zA-Z0-9._/@:=+-]+$/.test(s)
      ? s
      : "'" + s.replaceAll("'", "'\"'\"'") + "'";
  };
  function download(filename, text) {
    const u = URL.createObjectURL(new Blob([text]));
    const a = el("a");
    a.href = u;
    a.download = filename;
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(u), 1500);
  }
  function showOutput(box, r) {
    box.replaceChildren();
    const h = el("h3", r.title);
    h.setAttribute("role", "status");
    box.append(h);
    if (r.note) {
      const n = el("p", r.note, "wb-helper");
      n.style.whiteSpace = "pre-wrap";
      box.append(n);
    }
    for (const v of r.rows || []) {
      const row = el("div", undefined, "wb-tool-result"),
        body = el("div");
      body.append(el("strong", v.title), el("small", v.detail));
      row.append(body);
      box.append(row);
    }
    if (r.total > r.rows?.length)
      box.append(
        el("small", "Showing " + r.rows.length + " of " + r.total + "."),
      );
    if (!r.total && !r.note && !r.download)
      box.append(
        el("p", "No results for this project and selection.", "empty"),
      );
    if (r.download)
      box.append(
        B(
          "Download " + r.extension.toUpperCase() + " report",
          () =>
            download(
              "goguardian-report-" +
                new Date().toISOString().replaceAll(":", "-").slice(0, 19) +
                "." +
                r.extension,
              r.download,
            ),
          "primary",
        ),
      );
  }
  function choose(id) {
    if (lastDraw?.ids.includes(id)) {
      active = id;
      lastDraw.build();
    }
  }
  function render(root, card) {
    const ids = card.actions;
    if (currentCard !== card.id || !ids.includes(active)) active = ids[0];
    currentCard = card.id;
    const picker = el("select"),
      label = el("label", "Choose a task");
    picker.id = "wb-operation";
    label.htmlFor = picker.id;
    opts(
      picker,
      ids.map((id) => [id, builders[id] || defs[id].title]),
      active,
    );
    const panel = el("div");
    root.append(label, picker, panel);
    function build() {
      const token = ++session;
      formVersion++;
      picker.value = active;
      panel.replaceChildren();
      if (builders[active]) {
        artifact(panel, active);
        return;
      }
      const d = defs[active],
        values = {},
        lines = [],
        inputs = {},
        out = el("div", undefined, "wb-results"),
        control = el("div", undefined, "wb-tool-form");
      for (const f of d.fields) {
        const o = typeof f.options === "function" ? f.options() : f.options;
        values[f.key] = Object.hasOwn(connection, f.key)
          ? connection[f.key]
          : (f.value ?? o?.[0]?.[0] ?? "");
        if (f.key === "api_key")
          values.api_key = secrets.get(cacheKey(values)) || "";
        if (o && !o.some((x) => x[0] === values[f.key]))
          values[f.key] = o[0]?.[0] || "";
      }
      const current = () =>
        session === token && tab === "workbench" && panel.isConnected;
      panel.append(el("p", d.info, "wb-scenario"), control);
      const command = el("pre", undefined, "wb-code"),
        error = el("p", undefined, "field-error");
      error.setAttribute("role", "alert");
      const go = B(
        d.id === "models"
          ? "Find models"
          : d.id === "report"
            ? "Generate report"
            : "Run in Studio",
        run,
        "primary",
      );
      go.id = "wb-tool-run";
      for (const f of d.fields) {
        const box = el("div", undefined, "wb-field"),
          id = "wb-tool-" + f.key,
          lab = el("label", f.label),
          o = typeof f.options === "function" ? f.options() : f.options;
        lab.htmlFor = id;
        const input = el(o ? "select" : "input");
        input.id = id;
        inputs[f.key] = input;
        if (o) opts(input, o, values[f.key]);
        else if (f.type === "checkbox") {
          input.type = "checkbox";
          input.checked = !!values[f.key];
        } else {
          input.type = f.type || "text";
          if (f.type === "password") {
            input.autocomplete = "off";
            input.spellcheck = false;
          }
          input.value = values[f.key];
          if (f.type === "number") {
            input.min = "1";
            input.step = "1";
          }
        }
        if (f.required) input.setAttribute("aria-required", "true");
        if (f.type === "checkbox") {
          lab.prepend(input);
          lab.className = "wb-check";
          box.append(lab);
        } else box.append(lab, input);
        if (f.help) box.append(el("small", f.help));
        lines.push([f, box]);
        const onChange = () => {
          refreshValue();
          if (f.key === "api_key")
            secrets.set(cacheKey(values), values.api_key);
          if (f.key === "endpoint" && inputs.api_key) {
            inputs.api_key.value = values.api_key =
              secrets.get(cacheKey(values)) || "";
          }
          if (f.key === "provider") {
            connection.endpoint =
              input.value === "ollama"
                ? "http://127.0.0.1:11434"
                : "http://127.0.0.1:8000/v1";
            connection.model = "";
            build();
            return;
          }
          invalidate();
        };
        const refreshValue = () => {
          values[f.key] =
            f.type === "checkbox"
              ? input.checked
              : f.type === "number"
                ? input.value === ""
                  ? ""
                  : Number(input.value)
                : input.value;
          if (Object.hasOwn(connection, f.key))
            connection[f.key] = values[f.key];
        };
        input.addEventListener(
          o || f.type === "checkbox" ? "change" : "input",
          onChange,
        );
        if (f.pick && live)
          box.append(
            B("Pick from project", () => {
              box.querySelector(".wb-pick")?.remove();
              wbFields.picker(
                box,
                (v) => {
                  input.value = v;
                  onChange();
                },
                f.pick,
              );
            }),
          );
        if (f.model) {
          const datalist = el("datalist");
          datalist.id = "wb-models";
          input.setAttribute("list", datalist.id);
          for (const n of modelIDs.get(cacheKey(values)) || [])
            datalist.append(el("option", n));
          box.append(datalist);
          if (live)
            box.append(
              B("Find available models", async () => {
                const v = formVersion;
                try {
                  const r = await api("workbench", {
                    tool: {
                      action: "models",
                      provider: values.provider,
                      endpoint: values.endpoint,
                      api_key:
                        values.provider === "openai" ? values.api_key : "",
                    },
                  });
                  if (!current() || v !== formVersion) return;
                  modelIDs.set(cacheKey(values), r.models || []);
                  datalist.replaceChildren();
                  for (const n of r.models || [])
                    datalist.append(el("option", n));
                  const select = el("select");
                  select.setAttribute("aria-label", "Discovered models");
                  opts(
                    select,
                    [
                      ["", "Choose a discovered model"],
                      ...(r.models || []).map((n) => [n, n]),
                    ],
                    "",
                  );
                  select.onchange = () => {
                    if (select.value) {
                      input.value = select.value;
                      onChange();
                    }
                  };
                  box
                    .querySelector("[aria-label='Discovered models']")
                    ?.remove();
                  box.append(select);
                  error.textContent = r.models?.length
                    ? ""
                    : "No models found on this server.";
                } catch (e) {
                  if (current()) error.textContent = e.message;
                }
              }),
            );
        }
        control.append(box);
      }
      function valid() {
        return d.fields.filter(
          (f) =>
            (!f.when || f.when(values)) &&
            (f.required || f.options) &&
            (f.type === "checkbox"
              ? !values[f.key]
              : String(values[f.key] ?? "").trim() === ""),
        );
      }
      function redraw() {
        for (const [f, b] of lines) b.hidden = !!f.when && !f.when(values);
        const missing = valid();
        command.textContent = missing.length
          ? "Fill in " +
            missing.map((f) => f.label).join(", ") +
            " to prepare the command."
          : ["guardgo", ...d.command(values)].map(quote).join(" ");
        copyButton.disabled = !!missing.length;
        go.disabled = !!missing.length;
      }
      function invalidate() {
        formVersion++;
        error.textContent = "";
        out.replaceChildren();
        redraw();
      }
      async function run() {
        if (valid().length) return;
        const v = ++formVersion,
          signature = JSON.stringify(draft);
        error.textContent = "";
        out.replaceChildren(el("p", "Working…", "wb-helper"));
        go.disabled = true;
        const tool = { action: d.id };
        for (const f of d.fields)
          if (!f.when || f.when(values)) tool[f.key] = values[f.key];
        try {
          const r = await api("workbench", { policy: draft, tool });
          if (!current() || v !== formVersion) return;
          if (signature !== JSON.stringify(draft)) {
            out.replaceChildren(
              el("p", "The draft changed. Run again for updated results."),
            );
            return;
          }
          if (d.id === "models") modelIDs.set(cacheKey(values), r.models || []);
          showOutput(out, r);
          if (d.id === "semantic-duplicates") {
            values.include_code = false;
            inputs.include_code.checked = false;
          }
        } catch (e) {
          if (current() && v === formVersion) {
            out.replaceChildren();
            error.textContent = e.message;
          }
        } finally {
          if (current() && v === formVersion) redraw();
        }
      }
      const copyButton = B("Copy command", async () => {
        try {
          await navigator.clipboard.writeText(command.textContent);
          notice("Command copied.", "success");
        } catch {
          const sel = getSelection(),
            range = document.createRange();
          range.selectNodeContents(command);
          sel.removeAllRanges();
          sel.addRange(range);
          notice("Command selected. Use your device’s Copy command.");
        }
      });
      copyButton.id = "wb-copy-command";
      const actions = el("div", undefined, "wb-actions");
      if (live && d.liveAction) actions.append(go);
      const more = el("details");
      more.open = !live || !d.liveAction;
      more.append(
        el(
          "summary",
          live && d.liveAction
            ? "Use the CLI instead"
            : "Prepare a terminal command",
        ),
        el(
          "p",
          d.liveAction
            ? "The CLI reads files saved on disk. Save or apply your draft as appropriate before running the command."
            : "Run this in the environment described above. Studio only prepares the command.",
          "small muted",
        ),
        command,
        copyButton,
      );
      panel.append(actions, error, out, more);
      out.id = "wb-tool-output";
      out.setAttribute("aria-live", "polite");
      redraw();
    }
    picker.onchange = () => {
      active = picker.value;
      build();
    };
    lastDraw = { ids, build };
    build();
  }
  function artifact(panel, id) {
    const task = id === "task-builder",
      seed = task
        ? {
            version: 1,
            id: "change",
            description: "Add a documented feature.",
            allowed_paths: ["src/**", "docs/**"],
            required_tests: array(draft, "validation_checks").map((x) => x.id),
            max_evidence_age_hours: 24,
          }
        : {
            version: 1,
            cases: [
              { name: "Passing example", fixture: "good", expect: {} },
              { name: "Failing example", fixture: "bad", expect: {} },
            ],
          };
    if (!artifacts.has(id))
      artifacts.set(id, { doc: seed, test: { changed: ["src/feature.go"] } });
    const { doc: o, test } = artifacts.get(id);
    const mandatory = task
      ? array(draft, "validation_checks").map((c) => c.id)
      : [];
    if (task)
      o.required_tests = [
        ...new Set([...(o.required_tests || []), ...mandatory]),
      ];
    const fields = el("div", undefined, "wb-tool-form"),
      out = el("div", undefined, "wb-results"),
      err = el("p", undefined, "field-error");
    err.setAttribute("role", "alert");
    out.id = "wb-tool-output";
    let seq = 0;
    const field = (key, label, type = "text", extra = {}) => ({
      key,
      label,
      type,
      ...extra,
    });
    const defs = task
      ? [
          field("id", "Task name"),
          field("description", "What should the agent deliver?"),
          field("allowed_paths", "Where may the agent work?", "list", {
            paths: true,
          }),
          field("forbidden_paths", "Keep these paths untouched", "list", {
            paths: true,
          }),
          field("required_changes", "These paths must change", "list", {
            paths: true,
          }),
          field("max_changed_files", "Maximum changed files", "number"),
          field("required_tests", "Independent tests to pass", "list", {
            locked: mandatory,
            help: "Project tests are included automatically. Add any extra tests for this task.",
          }),
          field("public_key", "Runner’s Ed25519 public key", "text", {
            help: "Only the public key belongs here. Required when tests are listed.",
          }),
          field(
            "max_evidence_age_hours",
            "Maximum evidence age in hours",
            "number",
          ),
        ]
      : [
          field("cases", "Example projects", "records", {
            one: "example",
            seed: { name: "Example", fixture: "example", expect: {} },
            fields: [
              field("name", "Example name"),
              field("fixture", "Fixture folder next to this plan"),
              field("expect", "Expected findings by rule ID", "map", {
                help: "Leave empty for a passing case. Use a rule ID and positive count for a failing case.",
              }),
              field(
                "expect_evaluated",
                "Expected evaluated units by standard ID",
                "map",
              ),
            ],
          }),
          field(
            "require_covered",
            "Standards needing positive and negative coverage",
            "list",
          ),
        ];
    const changed = () => {
      seq++;
      artifactDirty.add(id);
      out.replaceChildren();
      err.textContent = "";
    };
    panel.append(
      el(
        "p",
        task
          ? "Define the allowed edit area, the changes you expect and the independent tests required for delivery."
          : "Design passing and failing example projects. Save the downloaded plan next to their folders.",
        "wb-scenario",
      ),
      fields,
    );
    const flush = wbFields.mount(fields, defs, o, {
      prefix: "wb-art",
      changed,
      services: { error: (t) => (err.textContent = t) },
    });
    const flushTest = task
      ? wbFields.mount(
          fields,
          [
            field(
              "changed",
              "Example changed paths for the scope test",
              "list",
            ),
          ],
          test,
          { prefix: "wb-art", changed },
        )
      : () => {};
    async function check(save) {
      try {
        flush();
        flushTest();
        const version = ++seq,
          doc = copy(o);
        if (!task) {
          for (const c of doc.cases)
            for (const k of ["expect", "expect_evaluated"])
              if (c[k])
                for (const key of Object.keys(c[k])) {
                  const n = Number(c[k][key]);
                  if (!Number.isInteger(n) || n < 1)
                    throw Error(
                      "Expected finding counts must be positive whole numbers.",
                    );
                  c[k][key] = n;
                }
        }
        if (
          task &&
          (!/^[A-Za-z0-9._-]{1,100}$/.test(doc.id) ||
            !doc.description ||
            !doc.allowed_paths?.length)
        )
          throw Error(
            "Enter a task name, description and at least one allowed path.",
          );
        if (
          task &&
          doc.required_tests?.length &&
          (!/^[A-Za-z0-9+/]{43}=$/.test(doc.public_key || "") ||
            !(
              doc.max_evidence_age_hours >= 1 &&
              doc.max_evidence_age_hours <= 720
            ))
        )
          throw Error(
            "Tests need a valid Ed25519 public key and an evidence age between 1 and 720 hours.",
          );
        if (!task && !doc.cases?.length)
          throw Error("Add at least one fixture.");
        if (live) {
          const r = await api("workbench", {
            policy: draft,
            tool: {
              action: task ? "task-preview" : "lab-preview",
              document: doc,
              changed: test.changed || [],
            },
          });
          if (version !== seq || !panel.isConnected) return;
          showOutput(out, r);
        }
        if (save) {
          download(
            task ? doc.id + ".task.json" : "rule-lab.json",
            JSON.stringify(doc, null, 2) + "\n",
          );
          notice(
            live
              ? "Validated document downloaded."
              : "Document downloaded. Validate it in local Studio before use.",
          );
          artifactDirty.delete(id);
        }
      } catch (e) {
        err.textContent = e.message;
      }
    }
    const actions = el("div", undefined, "wb-actions");
    if (live)
      actions.append(
        B(
          task ? "Try sample changes" : "Validate fixture plan",
          () => check(false),
          "primary",
        ),
      );
    actions.append(
      B(task ? "Download task" : "Download fixture plan", () => check(true)),
    );
    panel.append(actions, err, out);
    actions.append(
      B("Reset this form", () => {
        if (!confirm("Reset this form to its example values?")) return;
        artifacts.delete(id);
        artifactDirty.delete(id);
        lastDraw.build();
      }),
    );
  }
  return { render, choose, defs, download, quote };
})();
