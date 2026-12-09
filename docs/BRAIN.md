# Architecture advice, reuse and approval

Start with the [local-model tutorial](LOCAL_MODELS.md) to connect oMLX, select a model, and verify your installation.

`guardgo inspect` inventories the selected snapshot. `inspect --deep` additionally builds a syntax index. `guardgo templates` looks for evidence of common layouts. `guardgo propose --deep` creates a reviewable starting policy. None of these commands requires a model.

`guardgo brain --model <chat-model>` adds an advisory model report. It sends bounded metadata including observed paths, symbol names, links and approved layers. Evidence paths must exist. Proposed layers must match the observed structure and cannot replace approved layers. A valid proposal still needs a maintainer to review its rationale, check it against the code, and approve a separate policy change.

## Search for reuse

| Command | Result |
|---|---|
| `guardgo plan --query 'add a research agent'` | Candidate symbols, related files, protected paths and applicable guidance |
| `guardgo similar --query 'calculate a sale price'` | Local lexical search |
| `guardgo similar --provider openai --model <embedding-model> --query 'sale price'` | Model-ranked shortlist. `--include-code` includes bounded function bodies. |
| `guardgo duplicates --provider openai --model <embedding-model> --include-code` | Candidate pairs ranked by cosine similarity, with an explicit truncation indicator |
| `guardgo impact --file src/example.py` | Files affected through reverse resolved dependencies |

Ollama is the default provider on port 11434. The OpenAI-compatible provider defaults to port 8000 and accepts a local base path. The HTTP client disables proxies and redirects. A local server can still be configured to forward requests. Use one you trust.

Candidate ranking is advisory. Exact equivalence, behavior, responsibility and the desirability of a shared abstraction require independent review.
