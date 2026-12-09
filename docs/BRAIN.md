# Architecture Brain: observation, advice, approval

1. `inspect` gathers recognized manifests, framework hints, naming conventions, source directories, tests and Go imports; `inspect --deep` adds AST-based symbols/edges.
2. `templates` suggests common layouts (layered/ports-and-adapters when matching directory evidence exists, Python src layout, Go internal packages, TS feature modules, generic modular). Its layer templates are deliberately not silently activated.
3. `propose --deep` emits a conservative reviewable policy with language adapters, common source roots/aliases and protected governance paths. It does not convert observed forbidden imports into approved permissions.
4. `brain --model <installed-model>` calls Ollama's `/api/chat` using bounded metadata. It accepts a typed JSON report, validates evidence paths and candidate layers against the snapshot, rejects invented paths and overlapping layer rules, and optionally emits a full draft preserving loaded protections. Existing approved layers cannot be replaced by model output. A draft is never written to the project automatically.
5. The maintainer reviews current violations, makes design decisions, and independently commits a policy. `check` has no model dependency.

The local model endpoint must be a plain HTTP loopback origin (default `http://127.0.0.1:11434`); redirects and proxies are disabled by the production client. The model service itself must be trustworthy and configured not to forward data. Model responses may be incorrect, incomplete or manipulated by repository names. Confidence labels are not calibrated and evidence existence is not proof of reasoning. Review the content; never execute commands suggested by a model.

## Reuse and duplicates

`plan` and `similar` without model use token overlap of symbol names/paths; `impact` traverses reverse resolved dependencies. `similar --model <embedding-model>` calls `/api/embed` with a bounded candidate shortlist. `--include-code` explicitly permits bounded function source snippets to be sent to the local endpoint. `duplicates --model <embedding-model> --include-code` compares pairs of function embeddings; threshold default 0.85, 2–128 candidates, at most 100 results, explicitly reports truncation. For very large repos use smaller focused repository/module analysis or add a future persisted index. This is a similarity heuristic, not semantic equivalence, proof of duplication or a fully exhaustive code search.

```sh
guardgo templates > /tmp/templates.json
guardgo brain --model qwen3:4b > /tmp/brain.json
guardgo plan --query 'reuse business validation'
guardgo similar --query 'validate business pricing' --model nomic-embed-text
guardgo duplicates --model nomic-embed-text --include-code --limit 64
```

Ollama must be running and models installed. No automatic download, cloud API, or AI decision in CI. The release tests exercise the real HTTP client and response validation against a local mock service; actual SLM inference/model quality has not been tested in the build environment.
