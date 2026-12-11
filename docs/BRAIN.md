# Find code to reuse

Start with the change you want to make. GoGuardian can look for existing symbols and follow their imports before you add a new implementation.

## 🔎 Trace a price calculation

In the [Bookshop example](../examples/studio-workbench/), open a terminal at the project root. The Python adapter needs Python 3.11+.

```sh
guardgo similar --query 'book price'
guardgo impact --file src/domain/price.py
```

Read the candidate symbols from the first command. The second follows resolved dependencies back to files that use the price module. Inspect the callers to decide whether changing that module would solve the task.

| Your question | Command |
|---|---|
| Which rules and files apply to my task? | `guardgo plan --query 'calculate a sale price'` |
| What symbols and imports exist? | `guardgo inspect --deep` |
| Which layouts does the project resemble? | `guardgo templates` |
| What policy could fit the observed structure? | `guardgo propose --deep` |

## 🤖 Add model-assisted ranking

Use a [local model](LOCAL_MODELS.md) when you want suggestions beyond lexical search. Ollama defaults to port 11434. An OpenAI-compatible provider defaults to port 8000 and accepts a local base path. Use a server you trust, including its forwarding configuration.

| Task | Command and input |
|---|---|
| Rank a shortlist | `guardgo similar --provider openai --model MODEL_ID --query 'sale price'` sends the query, paths and symbol names. |
| Compare function bodies | `guardgo duplicates --provider openai --model MODEL_ID --include-code` sends bounded function text and returns pairs ranked by cosine similarity. |
| Suggest an architecture change | `guardgo brain --model MODEL_ID` sends bounded metadata, observed links and approved layers. |

A proposal must reference real paths and respect approved layers. Review its rationale and the actual code before approving any policy change. Similar code can serve different purposes.
