"use strict";

// Declarative editor controls. Paths match the public v1 policy, including
// nested conditions. No presentation-only values are written into the policy.
const studioCatalog = (() => {
  const f = (key, label, type = "text", extra = {}) => ({
    key,
    label,
    type,
    ...extra,
  });
  const list = (k, l, extra = {}) => f(k, l, "list", extra),
    scope = (k, l, extra = {}) => list(k, l, { paths: true, ...extra });
  const flag = (k, l, help) => f(k, l, "toggle", { help }),
    num = (k, l, help) => f(k, l, "number", { help });
  const choice = (k, l, options) => f(k, l, "choice", { options });
  const options = (...v) => v.map((x) => (typeof x === "string" ? [x, x] : x));
  const severity = choice(
    "severity",
    "When a rule is broken",
    options(
      ["error", "Error · fail the check"],
      ["warning", "Warning · report it"],
    ),
  );
  const optSeverity = {
    ...severity,
    options: [["", "Use the default"], ...severity.options],
  };
  const paths = scope("paths", "Files to check", {
      suggest: ["**", "src/**", "**/*.go", "**/*.py", "**/*.ts"],
    }),
    except = scope("except", "Skip these paths");
  const language = choice(
    "language",
    "Source language",
    options(
      ["go", "Go"],
      ["python", "Python"],
      ["typescript", "TypeScript and JavaScript"],
    ),
  );
  const nested = (k, l, fields, seed, one) =>
    f(k, l, "records", { fields, seed, one });
  const id = f("id", "Rule ID", "text", {
    more: true,
    help: "Studio creates a unique ID. Keep it stable when other tools refer to it.",
  });
  const rx = (k, l, extra = {}) => f(k, l, "pattern", extra);
  const evidence = [
    choice(
      "kind",
      "Look for",
      options(
        ["import", "An import"],
        ["call", "A function call"],
        ["jsx", "A JSX element"],
      ),
    ),
    rx("module_regex", "Library or module", { exact: true }),
    rx("member_regex", "Function or element", {
      exact: true,
      help: "Required for a call or JSX element. Leave blank for an import.",
    }),
  ];
  const evidenceBlock = (k, l) =>
    nested(
      k,
      l,
      evidence,
      { kind: "import", module_regex: "^log$" },
      "condition",
    );
  const req = [
    id,
    scope("any_of", "One of these file names or patterns", {
      suggest: ["README.md", "**/*_test.go", "tests/**"],
    }),
    scope("when_present", "Only when one of these exists"),
    num("min", "Minimum matches", "Blank means one."),
    num("max", "Maximum matches", "Blank allows any number."),
    flag("non_empty", "Require files to have content"),
  ];
  const content = [
    id,
    scope("paths", "Files inside the component"),
    list("require_regex", "Text that must appear", { patterns: true }),
    list("forbid_regex", "Text that must stay out", { patterns: true }),
  ];
  const blocked = [
    f("import", "Import to block", "text", {
      placeholder: "example.org/library",
    }),
    f("reason", "Why should contributors avoid it?"),
    paths,
    except,
  ];
  const groups = [
    ["files", "Files & folders", "01"],
    ["code", "Code & architecture", "02"],
    ["team", "Team & tests", "03"],
    ["ship", "Delivery & CI", "04"],
    ["tools", "Project tools", "05"],
  ];
  const cards = [];
  const card = (id, group, title, desc, mode, extra) => {
    const o = { id, group, title, desc, mode, ...extra };
    cards.push(o);
    return o;
  };
  const go = (id, g, t, d, tab) => card(id, g, t, d, "Open workspace", { tab });
  const settings = (id, g, t, d, mode, fields) =>
    card(id, g, t, d, mode, { fields });
  const many = (id, g, t, d, mode, path, single, fields, seed) =>
    card(id, g, t, d, mode, { path, single, fields, seed });
  go(
    "tree",
    "files",
    "Folder structure",
    "Draw the files and folders each project needs, then check what is missing.",
    "structure",
  );
  settings(
    "file-scope",
    "files",
    "Protect or ignore paths",
    "Pick files to protect, tests to preserve, manifests to review, or folders to leave out.",
    "Git changes",
    [
      scope("protected_paths", "Protect against changes", {
        suggest: [".github/workflows/**", ".guardgo.json"],
      }),
      scope("protected_test_paths", "Preserve existing test files", {
        suggest: ["**/*_test.go", "**/tests/**"],
      }),
      scope("dependency_files", "Review dependency changes", {
        suggest: ["**/package.json", "**/go.mod", "**/pyproject.toml"],
      }),
      scope("ignore", "Leave out of scans", {
        suggest: ["**/dist/**", "**/vendor/**", "**/node_modules/**"],
        help: "Ignored paths can hide findings. Review this list before applying.",
      }),
    ],
  );
  const custom = (k, label, pattern) =>
    many(
      k,
      "files",
      label,
      k === "file_rules"
        ? "Choose a naming style and try a good or bad example."
        : k === "text_rules"
          ? "Catch a word or pattern anywhere in a file."
          : "Flag newly introduced matches when comparing Git changes.",
      k === "new_text_rules" ? "Git changes" : "File scan",
      k,
      "rule",
      [
        f("message", "What should the author change?"),
        paths,
        rx(pattern, k === "file_rules" ? "Allowed filename" : "Text to flag", {
          naming: k === "file_rules",
        }),
        severity,
        id,
      ],
      {
        id: "CUSTOM.RULE",
        paths: ["**"],
        [pattern]:
          k === "file_rules" ? "^[a-z0-9]+(-[a-z0-9]+)*[.][a-z0-9]+$" : "FIXME",
        severity: "warning",
        message:
          k === "file_rules"
            ? "Use a lowercase filename with hyphens."
            : "Resolve the FIXME before delivery.",
      },
    );
  custom("file_rules", "Filename conventions", "name_regex");
  custom("text_rules", "Unwanted text", "regex");
  custom("new_text_rules", "Text added in Git", "regex");
  many(
    "component_contracts",
    "files",
    "Repeated components",
    "Design one component. Set the files, contents and boundaries every matching folder should have.",
    "File scan",
    "component_contracts",
    "component",
    [
      scope("roots", "Component folders", {
        suggest: ["src/features/*", "packages/*", "services/*"],
      }),
      nested(
        "required",
        "Files each component needs",
        req,
        { id: "file", any_of: ["README.md"], non_empty: true },
        "file requirement",
      ),
      optSeverity,
      num(
        "min_instances",
        "Minimum number of components",
        "Zero allows an empty group.",
      ),
      scope("exclude_roots", "Exclude these component folders"),
      rx("name_regex", "Allowed folder name", { naming: true }),
      scope("allowed_files", "Only allow these files", {
        relative: true,
        help: "Paths start inside each component folder.",
      }),
      scope("forbidden_files", "Never allow these files", {
        relative: true,
        help: "Paths start inside each component folder.",
      }),
      nested(
        "content",
        "Rules for file contents",
        content,
        { id: "content", paths: ["README.md"], require_regex: ["Overview"] },
        "content rule",
      ),
      flag("protect_instances", "Flag a removed or moved component in Git"),
      flag(
        "isolate_imports",
        "Keep imports inside each component",
        "Enable at least one source language in Language analysis.",
      ),
      scope("shared_imports", "Shared imports allowed through isolation"),
      id,
    ],
    {
      id: "component",
      roots: ["src/features/*"],
      required: [{ id: "readme", any_of: ["README.md"], non_empty: true }],
    },
  );
  many(
    "layers",
    "code",
    "Architecture boundaries",
    "Choose which layers may depend on one another in a connection grid.",
    "File scan",
    "layers",
    "layer",
    [
      f("name", "Layer name", "text", { placeholder: "domain" }),
      scope("paths", "Folders in this layer", {
        suggest: ["src/domain/**", "src/app/**", "internal/**"],
      }),
      f("may_import", "May import these layers", "refs", { source: "layers" }),
    ],
    { name: "", paths: [], may_import: [] },
  );
  settings(
    "quality",
    "code",
    "Code quality limits",
    "Set line and complexity limits with editable starting values.",
    "File scan",
    [
      num(
        "quality.max_file_lines",
        "Lines per file",
        "Zero or blank turns this check off.",
      ),
      num(
        "quality.max_function_lines",
        "Lines per function",
        "Go functions. Zero or blank turns this check off.",
      ),
      num(
        "quality.max_complexity",
        "Function complexity",
        "Go functions. Higher values allow more branches.",
      ),
      { ...optSeverity, key: "quality.severity" },
      scope("quality.paths", "Files covered by limits", {
        suggest: ["**", "src/**", "**/*.go"],
        help: "Without a scope, limits apply to Go. Select All files to include other text files in the line limit.",
      }),
    ],
  );
  settings(
    "analysis",
    "code",
    "Language analysis",
    "Select parsers and decide how to handle dynamic imports, unresolved imports, cycles and duplicates.",
    "File scan",
    [
      f("analysis.languages", "Languages to analyze", "checks", {
        options: options(
          ["go", "Go"],
          ["python", "Python"],
          ["typescript", "TypeScript and JavaScript"],
        ),
      }),
      flag("analysis.forbid_cycles", "Report import cycles"),
      flag("analysis.forbid_dynamic_imports", "Flag dynamic imports"),
      flag(
        "analysis.require_resolved_local_imports",
        "Require local imports to resolve",
      ),
      num(
        "analysis.duplicate_min_nodes",
        "Minimum syntax nodes for a duplicate",
        "Zero or blank turns off duplicate checks.",
      ),
      {
        ...optSeverity,
        key: "analysis.duplicate_severity",
        label: "When a duplicate is found",
      },
      list("analysis.python_roots", "Python import roots", {
        suggest: [".", "src"],
      }),
      f("analysis.typescript_aliases", "TypeScript path aliases", "map", {
        help: "Map an import prefix ending in / to a folder, for example @/ to src/.",
      }),
    ],
  );
  many(
    "analysis-imports",
    "code",
    "Blocked imports",
    "Choose a library, where the restriction applies and what authors should do instead.",
    "File scan",
    "analysis.forbidden_imports",
    "import restriction",
    blocked,
    { import: "legacy", paths: ["**"], reason: "Use the supported library." },
  );
  settings(
    "go",
    "code",
    "Go checks",
    "Switch on Go safeguards and pick the packages that need tests or an architecture layer.",
    "File scan and Git",
    [
      flag("go.forbid_cgo", "Block cgo imports"),
      flag(
        "go.forbid_cycles",
        "Detect Go import cycles",
        "Set the Go module in Project identity.",
      ),
      flag("go.protect_existing_tests", "Protect existing Go tests in Git"),
      flag("go.forbid_test_skips", "Flag new skipped Go tests in Git"),
      flag(
        "go.forbid_new_suppressions",
        "Flag new suppression comments in Git",
      ),
      scope("go.require_package_tests", "Packages that need Go tests"),
      scope("require_layer_for", "Paths that must belong to a layer"),
    ],
  );
  many(
    "go-imports",
    "code",
    "Go import restrictions",
    "Block an import in Go files and allow exceptions for specific paths.",
    "File scan",
    "go.forbidden_imports",
    "import restriction",
    blocked,
    { import: "log", reason: "Use the project logger." },
  );
  many(
    "go-calls",
    "code",
    "Go call restrictions",
    "Flag a particular Go function call, such as a direct exit from a library.",
    "File scan",
    "go.forbidden_calls",
    "call restriction",
    [f("symbol", "Qualified function"), ...blocked.slice(1)],
    { symbol: "os.Exit", reason: "Return an error to the caller." },
  );
  many(
    "plugins",
    "code",
    "Custom language parsers",
    "Describe a trusted parser, its extensions and its pinned executable digest.",
    "Trusted CLI",
    "analysis.plugins",
    "parser",
    [
      f("language", "Language name"),
      list("extensions", "File extensions", { suggest: [".example"] }),
      f("executable", "Installed executable path"),
      f("sha256", "SHA-256 of the approved executable", {
        help: "Studio can save the definition. Executable parsers run in the CLI.",
      }),
    ],
    { language: "custom", extensions: [".example"] },
  );
  many(
    "standards",
    "team",
    "Engineering standards",
    "Write guidance or build a condition from imports, calls and JSX. Connect independent test evidence.",
    "Guidance or evidence",
    "standards",
    "standard",
    [
      f("instruction", "What should contributors do?"),
      f("reason", "Why does this matter?"),
      choice(
        "severity",
        "How should it be checked?",
        options(
          ["advisory", "Written guidance"],
          ["warning", "Static check · warning"],
          ["error", "Static check · error"],
          ["acceptance", "Independent test evidence"],
        ),
      ),
      paths,
      except,
      { ...language, when: "static" },
      {
        ...choice(
          "per",
          "Evaluate",
          options(
            ["", "Each file (default)"],
            ["file", "Each file"],
            ["scope", "All matching files together"],
          ),
        ),
        when: "static",
      },
      {
        ...flag("require_scope", "Require at least one matching source file"),
        when: "static",
      },
      ...[
        ["when_any", "Only when any condition matches"],
        ["require_all", "Require every condition"],
        ["require_any", "Require any one condition"],
        ["forbid", "Forbid these conditions"],
      ].map(([k, l]) => ({ ...evidenceBlock(k, l), when: "static" })),
      f("requires_checks", "Independent checks to pass", "refs", {
        source: "validation_checks",
        when: "evidence",
      }),
      id,
    ],
    {
      id: "STD.GUIDE",
      instruction: "Add a test for changed behavior.",
      reason: "Keep behavior repeatable.",
      severity: "advisory",
    },
  );
  many(
    "validation_checks",
    "team",
    "Independent tests",
    "Choose a familiar command and add its arguments one at a time. See which tests still need evidence.",
    "Independent runner",
    "validation_checks",
    "test",
    [
      f("description", "What does this test verify?"),
      list("command", "Program and arguments", {
        ordered: true,
        help: "The first chip is the executable. Each following chip is one argument.",
      }),
      f("working_directory", "Working folder", { placeholder: "." }),
      num(
        "timeout_seconds",
        "Timeout in seconds",
        "Zero uses the runner default. Maximum 7200.",
      ),
      id,
    ],
    {
      id: "test",
      description: "Run the project tests.",
      command: ["go", "test", "./..."],
    },
  );
  many(
    "exceptions",
    "team",
    "Time-limited exceptions",
    "Select a finding, record the reason, and choose when its exception expires.",
    "Exact finding",
    "exceptions",
    "exception",
    [
      f("rule", "Rule from the finding"),
      f("path", "Exact file from the finding"),
      f("fingerprint", "Finding fingerprint"),
      f("reason", "Why is this exception needed?"),
      f("expires", "Expiry date", "date"),
    ],
    {},
  );
  go(
    "packs",
    "team",
    "Ready-made rule sets",
    "Browse language and framework packs and add one to your draft.",
    "packs",
  );
  go(
    "flow",
    "ship",
    "Agent delivery decisions",
    "Connect decisions about commits, pull requests, checks and merges. Try a passing or failing scenario.",
    "flow",
  );
  go(
    "ci",
    "ship",
    "Save, import and set up CI",
    "Import a policy, back up your active policy, or add the GitHub Actions workflow.",
    "files",
  );
  go(
    "results",
    "ship",
    "Test results",
    "Run the draft and compare its findings with the current project rules.",
    "results",
  );
  settings(
    "project",
    "tools",
    "Project identity",
    "Name the project and set the Go module used for architecture checks.",
    "Project settings",
    [
      f("project", "Project name"),
      f("go_module", "Go module path", "text", {
        help: "Use the module line from go.mod for Go projects. Leave it blank in other projects.",
      }),
    ],
  );
  function tool(id, group, title, desc, actions) {
    card(id, group, title, desc, "Project tool", { actions });
  }
  tool(
    "explore",
    "tools",
    "Explore the project",
    "See languages, tool readiness, suggested layouts, symbols and import links.",
    [
      "inventory",
      "doctor",
      "templates",
      "index",
      "map",
      "scaffold",
      "explain",
      "standards",
      "validation-plan",
      "advise",
    ],
  );
  tool(
    "reuse",
    "tools",
    "Plan a change",
    "Find reusable functions, see which files depend on a change and spot duplicate code.",
    ["plan", "similar", "impact", "duplicates"],
  );
  tool(
    "models",
    "tools",
    "Local model assistant",
    "Discover local oMLX or Ollama models. Choose one for architecture advice or semantic search.",
    ["models", "brain", "semantic", "semantic-duplicates"],
  );
  tool(
    "review",
    "ship",
    "Review a Git change",
    "Try the draft on staged files, a commit, or your working tree. Review rule changes before applying.",
    [
      "git-check",
      "policy-diff",
      "simulate",
      "report",
      "fixture-builder",
      "rule-lab",
      "baseline",
    ],
  );
  tool(
    "runner",
    "ship",
    "Agent and release workflows",
    "Prepare checks, independent evidence, agent integration and release verification step by step.",
    [
      "task-builder",
      "delivery",
      "preflight",
      "pre-edit-hook",
      "agent-hook",
      "mcp",
      "run-checks",
      "accept",
      "keygen",
      "attest",
      "release-verify",
      "release-sign",
    ],
  );
  tool(
    "everyday",
    "tools",
    "Project commands",
    "Prepare CLI setup, imports, reusable packs, reports and terminal workflows.",
    [
      "onboard",
      "propose",
      "setup",
      "ci",
      "init",
      "tui",
      "studio",
      "import",
      "apply",
      "validate-policy",
      "packs",
      "pack",
      "compose",
      "review",
      "version",
      "help",
    ],
  );
  return {
    groups,
    cards,
    byId: Object.fromEntries(cards.map((c) => [c.id, c])),
  };
})();
