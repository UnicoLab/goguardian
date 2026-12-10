"use strict";

const wbFields = (() => {
  const B = (label, fn, cls) => actionButton(label, fn, cls);
  const own = (o, k) => (o != null && Object.hasOwn(o, k) ? o[k] : undefined);
  const get = (o, path) => path.split(".").reduce(own, o);
  function put(o, path, value) {
    const keys = path.split("."),
      last = keys.pop();
    for (const k of keys) {
      if (!o[k] || typeof o[k] !== "object") o[k] = {};
      o = o[k];
    }
    if (value === undefined || value === "") delete o[last];
    else o[last] = value;
  }
  const opts = (input, items, value) => {
    for (const [k, l] of items) {
      const opt = el("option", l);
      opt.value = k;
      input.append(opt);
    }
    if (value != null && !items.some((x) => x[0] === value)) {
      const opt = el("option", String(value));
      opt.value = value;
      input.append(opt);
    }
    input.value = value ?? items[0]?.[0] ?? "";
  };
  const literal = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const names = [
    [
      "hyphens",
      "lowercase-with-hyphens.ext",
      "^[a-z0-9]+(-[a-z0-9]+)*[.][a-z0-9]+$",
    ],
    [
      "underscores",
      "lowercase_with_underscores.ext",
      "^[a-z0-9]+(_[a-z0-9]+)*[.][a-z0-9]+$",
    ],
    ["pascal", "PascalCase.ext", "^[A-Z][A-Za-z0-9]*[.][a-z0-9]+$"],
  ];
  function exactValue(rx, exact = false) {
    if (!rx) return "";
    let text = rx;
    if (exact) {
      if (!text.startsWith("^") || !text.endsWith("$")) return null;
      text = text.slice(1, -1);
    }
    const value = text.replace(/\\([.*+?^${}()|[\]\\])/g, "$1");
    return literal(value) === text ? value : null;
  }
  function pattern(box, F, value, set, label) {
    const mode = el("select"),
      txt = el("input"),
      area = el("div", undefined, "wb-field-tools");
    const preset = F.naming && names.find((x) => x[2] === value);
    const plain = exactValue(value, F.exact || F.naming);
    const choices = [
      ...(F.naming ? names.map((x) => [x[0], x[1]]) : []),
      ["plain", F.exact || F.naming ? "Exact name" : "Literal text"],
      ["regex", "Advanced pattern (Go regexp)"],
    ];
    opts(
      mode,
      choices,
      preset ? preset[0] : plain !== null ? "plain" : "regex",
    );
    mode.setAttribute("aria-label", F.label + " format");
    txt.id = label.htmlFor;
    txt.setAttribute("aria-label", F.label);
    area.append(mode, txt);
    box.append(area);
    let lastPlain = plain ?? "",
      lastRegex = value || "",
      current = value || "";
    function update(changed) {
      const p = names.find((x) => x[0] === mode.value);
      txt.hidden = !!p;
      if (p) current = p[2];
      else if (mode.value === "regex") {
        if (changed) txt.value = lastRegex;
        current = lastRegex = txt.value;
      } else {
        if (changed) txt.value = lastPlain;
        lastPlain = txt.value;
        current = lastPlain
          ? (F.exact || F.naming ? "^" : "") +
            literal(lastPlain) +
            (F.exact || F.naming ? "$" : "")
          : "";
      }
      if (mode.value === "plain" || p) lastRegex = current;
      if (changed || document.activeElement === txt) set(current);
      return current;
    }
    txt.value = mode.value === "plain" ? lastPlain : lastRegex;
    update(false);
    mode.onchange = () => {
      update(true);
      status.textContent = "";
    };
    txt.oninput = () => {
      set(update(false));
      status.textContent = "";
    };
    const details = el("details", undefined, "wb-pattern"),
      summary = el("summary", "Try an example"),
      sample = el("input"),
      status = el("small");
    sample.setAttribute("aria-label", "Example for " + F.label);
    sample.placeholder = F.naming ? "order-history.ts" : "Enter an example";
    status.setAttribute("role", "status");
    let seq = 0;
    sample.oninput = () => {
      seq++;
      status.textContent = "";
    };
    const test = B("Try example", async () => {
      const v = ++seq,
        pattern = current,
        format = mode.value,
        input = sample.value;
      if (!input || !pattern) {
        status.textContent = "Enter a pattern and an example first.";
        return;
      }
      try {
        let match;
        if (live)
          match = (
            await api("workbench", {
              tool: { action: "pattern", query: pattern, sample: input },
            })
          ).matches;
        else if (format === "plain")
          match =
            F.exact || F.naming
              ? input === lastPlain
              : input.includes(lastPlain);
        else if (names.some((x) => x[0] === format))
          match = new RegExp(names.find((x) => x[0] === format)[2]).test(input);
        else {
          status.textContent =
            "Open local Studio to try this advanced pattern with the Go checker.";
          return;
        }
        if (v === seq && pattern === current)
          status.textContent = match
            ? F.naming
              ? "Matches the allowed name."
              : "Matches the pattern."
            : F.naming
              ? "Does not match the allowed name."
              : "Does not match the pattern.";
      } catch (e) {
        if (v === seq) status.textContent = e.message;
      }
    });
    details.append(summary, sample, test, status);
    box.append(details);
  }
  // Browse repository-relative entries from the fixed Studio snapshot. A
  // component's inner paths are relative to its own root and use suggestions.
  async function picker(box, onPick, mode = "files") {
    let seq = 0;
    const state = el("div", undefined, "wb-pick");
    box.append(state);
    async function show(dir = "", offset = 0, refresh = false) {
      const n = ++seq;
      state.replaceChildren(el("p", "Reading project paths…"));
      try {
        const r = await api("structure-browse", {
          policy: draft,
          directory: dir,
          offset,
          refresh,
        });
        if (n !== seq || !state.isConnected) return;
        state.replaceChildren(
          el("strong", dir || "Project root"),
          B("Close picker", () => state.remove()),
        );
        if (dir)
          state.append(
            B("↑ Parent folder", () => show(structureRules.parent(dir))),
          );
        for (const v of r.children || []) {
          const path = structureRules.join(dir, v.name);
          if (v.kind === "folder") {
            state.append(B(v.name + "/", () => show(path)));
            if (mode !== "file")
              state.append(
                B("Use " + v.name + "/", () => {
                  onPick(
                    mode === "directory"
                      ? path
                      : structureRules.encode(path, "file") + "/**",
                  );
                  state.remove();
                }),
              );
          } else if (mode !== "directory")
            state.append(
              B(v.name, () => {
                onPick(
                  mode === "file" ? path : structureRules.encode(path, "file"),
                );
                state.remove();
              }),
            );
        }
        if (!r.children?.length)
          state.append(el("small", "No checked files in this folder."));
        if (offset)
          state.append(
            B("Previous paths", () => show(dir, Math.max(0, offset - 80))),
          );
        if (offset + 80 < r.total)
          state.append(B("More paths", () => show(dir, offset + 80)));
      } catch (e) {
        if (n === seq)
          state.replaceChildren(
            el("p", e.message),
            B("Close picker", () => state.remove()),
          );
      }
    }
    await show("", 0, true);
  }
  function mount(parent, defs, obj, context = {}) {
    const prefix = context.prefix || "wb",
      flushers = [],
      visibility = [];
    const services = context.services || {},
      changed = context.changed || (() => {});
    let more;
    for (const F of defs) {
      let host = parent;
      if (F.more) {
        if (!more) {
          more = el("details");
          more.append(el("summary", "Identifier and advanced settings"));
          parent.append(more);
        }
        host = more;
      }
      const box = el("div", undefined, "wb-field");
      box.dataset.field = F.key;
      host.append(box);
      const cid = prefix + "-" + F.key.replaceAll(".", "-"),
        value = get(obj, F.key);
      const set = (v) => {
        put(obj, F.key, v);
        changed();
        for (const update of visibility) update();
      };
      const label = el("label", F.label);
      label.htmlFor = cid;
      box.append(label);
      if (F.when) {
        const update = () => {
          box.hidden =
            F.when === "static"
              ? !["error", "warning"].includes(obj.severity)
              : obj.severity === "advisory";
        };
        visibility.push(update);
        update();
      }
      const help = () => {
        if (F.help) {
          const h = el("p", F.help);
          h.id = cid + "-help";
          box.append(h);
          const i = document.getElementById(cid);
          i?.setAttribute("aria-describedby", h.id);
        }
      };
      if (F.type === "toggle") {
        const c = el("input");
        c.type = "checkbox";
        c.id = cid;
        c.checked = !!value;
        label.prepend(c);
        label.className = "wb-check";
        c.onchange = () => set(c.checked);
        help();
        continue;
      }
      if (F.type === "choice") {
        const c = el("select");
        c.id = cid;
        opts(
          c,
          F.key === "language"
            ? [
                ...F.options,
                ...(draft.analysis?.plugins || []).map((v) => [
                  v.language,
                  v.language,
                ]),
              ]
            : F.options,
          value,
        );
        c.onchange = () => set(c.value);
        box.append(c);
        help();
        continue;
      }
      if (F.type === "checks" || F.type === "refs") {
        const choices =
          F.options ||
          array(draft, F.source)
            .map((x) => [x.id || x.name, x.description || x.name || x.id])
            .filter((x) => F.source !== "layers" || x[0] !== obj.name);
        label.remove();
        const fieldset = el("fieldset", undefined, "wb-fieldset");
        fieldset.append(el("legend", F.label));
        box.append(fieldset);
        for (const [v, title] of choices) {
          const c = el("input"),
            lab = el("label", undefined, "wb-check");
          c.type = "checkbox";
          c.value = v;
          c.checked = (value || []).includes(v);
          lab.append(c, document.createTextNode(title));
          fieldset.append(lab);
          c.onchange = () => {
            const cur = get(obj, F.key) || [];
            set(
              c.checked
                ? [...new Set([...cur, v])]
                : cur.filter((x) => x !== v),
            );
          };
        }
        if (!choices.length)
          fieldset.append(
            el(
              "small",
              F.source === "layers"
                ? "Add another layer first to connect it here."
                : "Add an independent test first to select it here.",
            ),
          );
        help();
        continue;
      }
      if (F.type === "pattern") {
        pattern(box, F, value, set, label);
        help();
        continue;
      }
      if (F.type === "list") {
        let vals = Array.isArray(value) ? [...value] : [];
        const chips = el("div", undefined, "wb-chips"),
          row = el("div", undefined, "wb-field-tools"),
          input = el("input");
        input.id = cid;
        input.placeholder = F.ordered
          ? "One argument"
          : F.patterns
            ? "Enter text or a pattern"
            : F.paths
              ? "File, folder or pattern"
              : "Add a value";
        const fmt = F.patterns ? el("select") : null;
        if (fmt) {
          opts(
            fmt,
            [
              ["literal", "Literal text"],
              ["regex", "Go regular expression"],
            ],
            "literal",
          );
          fmt.setAttribute("aria-label", F.label + " format");
          row.append(fmt);
        }
        function draw() {
          chips.replaceChildren();
          vals.forEach((v, i) => {
            if (F.locked?.includes(v)) {
              chips.append(el("span", v + " · required", "wb-tag"));
              return;
            }
            const rem = B(v + " ×", () => {
              vals.splice(i, 1);
              set([...vals]);
              draw();
            });
            rem.setAttribute(
              "aria-label",
              "Remove " + v + (F.ordered ? " at position " + (i + 1) : ""),
            );
            chips.append(rem);
            if (F.ordered && i > 0) {
              const prev = B("←", () => {
                [vals[i], vals[i - 1]] = [vals[i - 1], vals[i]];
                set([...vals]);
                draw();
              });
              prev.setAttribute("aria-label", "Move " + v + " earlier");
              chips.append(prev);
            }
          });
        }
        function add(val) {
          if (val === "" || (!F.ordered && vals.includes(val))) return;
          vals.push(val);
          set([...vals]);
          draw();
        }
        function consume() {
          const v = F.ordered ? input.value : input.value.trim();
          if (v) add(fmt?.value === "literal" ? literal(v) : v);
          input.value = "";
        }
        input.oninput = changed;
        input.onkeydown = (e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            consume();
          }
        };
        flushers.push(consume);
        row.append(input, B("Add", consume));
        box.append(chips, row);
        draw();
        const choices = el("div", undefined, "wb-suggest");
        for (const v of F.suggest || [])
          choices.append(B(v === "**" ? "All files" : v, () => add(v)));
        if (live && F.paths && !F.relative && !context.relative)
          choices.append(
            B("Pick from project", () => {
              box.querySelector(".wb-pick")?.remove();
              picker(box, add);
            }),
          );
        if (choices.childNodes.length) box.append(choices);
        help();
        continue;
      }
      if (F.type === "records") {
        label.remove();
        let vals = Array.isArray(value) ? value : [];
        const head = el("div", undefined, "wb-title-row"),
          rows = el("div", undefined, "wb-nested"),
          children = [];
        const add = B("Add " + F.one, () => {
          const item = copy(F.seed);
          if (item.id) {
            const base = item.id;
            let n = 2;
            const taken = [
              ...vals,
              ...(context.component?.required || []),
              ...(context.component?.content || []),
            ];
            while (taken.some((x) => x.id === item.id))
              item.id = base + "-" + n++;
          }
          vals = [...vals, item];
          set(vals);
          draw(vals.length - 1);
        });
        head.append(el("strong", F.label), add);
        box.append(head, rows);
        function draw(open = -1) {
          rows.replaceChildren();
          children.length = 0;
          vals.forEach((v, i) => {
            const entry = el("details"),
              sum = el(
                "summary",
                v.id ||
                  [v.kind, v.module_regex].filter(Boolean).join(" · ") ||
                  F.one + " " + (i + 1),
              ),
              inner = el("div");
            entry.open = i === open;
            entry.append(sum, inner);
            rows.append(entry);
            children.push(
              mount(inner, F.fields, v, {
                ...context,
                prefix: cid + "-" + i,
                relative: context.relative || !!context.component,
                changed,
              }),
            );
            inner.append(
              B(
                "Remove " + F.one,
                () => {
                  if (!confirm("Remove this " + F.one + " from the edit?"))
                    return;
                  vals = vals.filter((_, idx) => idx !== i);
                  set(vals);
                  draw();
                },
                "danger",
              ),
            );
          });
          if (!vals.length) rows.append(el("small", "None added."));
        }
        draw();
        flushers.push(() => children.forEach((child) => child()));
        help();
        continue;
      }
      if (F.type === "map") {
        label.remove();
        const map = Object.assign(Object.create(null), value || {}),
          row = el("div", undefined, "wb-field-tools"),
          k = el("input"),
          v = el("input"),
          items = el("div", undefined, "wb-chips");
        const counts = F.key === "expect" || F.key === "expect_evaluated";
        k.placeholder = counts ? "STD.EXAMPLE" : "@/";
        v.placeholder = counts ? "1" : "src/";
        k.setAttribute("aria-label", counts ? "Rule ID" : "Import prefix");
        v.setAttribute(
          "aria-label",
          counts ? "Expected count" : "Target folder",
        );
        if (counts) {
          v.type = "number";
          v.min = "1";
          v.step = "1";
        }
        function sync() {
          set(Object.fromEntries(Object.entries(map)));
          draw();
        }
        function draw() {
          items.replaceChildren();
          for (const [a, b] of Object.entries(map))
            items.append(
              B(a + " → " + b + " ×", () => {
                delete map[a];
                sync();
              }),
            );
        }
        function add() {
          if (!k.value && !v.value) return;
          if (!k.value.trim() || !v.value.trim())
            throw Error(
              counts
                ? "Enter a rule ID and a count."
                : "Enter both the import prefix and its target folder.",
            );
          map[k.value.trim()] = v.value.trim();
          k.value = v.value = "";
          sync();
        }
        row.append(
          k,
          v,
          B("Add mapping", () => {
            try {
              add();
            } catch (e) {
              services.error?.(e.message);
            }
          }),
        );
        k.oninput = v.oninput = changed;
        box.append(el("strong", F.label), items, row);
        draw();
        flushers.push(add);
        help();
        continue;
      }
      const c = el("input");
      c.id = cid;
      c.type =
        F.type === "number" ? "number" : F.type === "date" ? "date" : "text";
      if (F.type === "number") {
        c.min = "0";
        c.step = "1";
      }
      c.value = value ?? "";
      if (F.placeholder) c.placeholder = F.placeholder;
      c.oninput = () =>
        set(
          F.type === "number"
            ? c.value === ""
              ? undefined
              : Number(c.value)
            : c.value,
        );
      box.append(c);
      help();
    }
    return () => {
      for (const fn of flushers) fn();
    };
  }
  return { mount, picker, get, put, opts, B, literal };
})();
