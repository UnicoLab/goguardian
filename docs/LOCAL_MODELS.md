# Use oMLX and small models on your Mac

This tutorial connects GoGuardian to a local OpenAI-compatible server. You will list installed models, ask for a validated architecture report, and rank functions with an embedding model. All examples use loopback. Your code checks and acceptance gates work when the server is stopped.

| What you want | Model to load | Input sent to the local server |
|---|---|---|
| 💬 Ask for architecture advice | Chat model | Bounded project metadata and evidence paths. |
| 🔍 Find functions related to a query | Embedding model | Your query, symbol names and paths. |
| 🧩 Compare function bodies | Embedding model | Bounded source text when you select **Include code**. |

## 1. Start oMLX and select two models

On an Apple Silicon Mac, install the menu-bar app using the [official oMLX setup guide](https://github.com/jundot/omlx#quick-start). Start its server. The default OpenAI-compatible API base is `http://127.0.0.1:8000/v1`. Use a local-only bind when the service is just for you.

Choose a chat model for advice and an embedding model for similarity. These combinations completed the GoGuardian smoke test on an Apple M3 Max running oMLX 0.8.5.

| Job | Tested oMLX model ID | What was verified |
|---|---|---|
| Architecture advice | `LFM3-1.7B-MLX-4bit` | Smallest tested chat model. Its report passed the Go schema and evidence checks on the sample. |
| Architecture advice | `LFM2.5-8B-A1B-MLX-4bit` | Completed the same task as a second chat-model option. |
| Semantic search | `embeddinggemma-300m-4bit` | Returned numeric embeddings for two functions, which GoGuardian ranked and compared. |

The tests establish interoperability on a small fixture. They do not measure model quality, latency or memory requirements. The IDs are names served by this oMLX installation. Use the exact IDs returned by yours.

## 2. Verify connectivity

```sh
guardgo models --provider openai --endpoint http://127.0.0.1:8000/v1
```

The result is a JSON list of available model IDs. If your server requires authentication, set `GUARDGO_MODEL_API_KEY` in your shell using your secret manager. The client sends it as a bearer token. Keep it out of repository files, command arguments, screenshots and reports.

## Use a local model in Studio

1. Open **All capabilities → Local model assistant → List local models**.
2. Select **OpenAI-compatible / oMLX**, enter the loopback address, and select **Find models**.
3. If the server requires authentication, enter its key in the masked field. Studio keeps it in memory for that endpoint until the page closes or reloads. Policies and copied commands omit it.

Choose **Ask for architecture advice** and pick a chat model, or choose **Search with an embedding model** and pick an embedding model. Architecture advice uses bounded project metadata. Semantic search sends the query, symbol names and paths. Comparing function bodies is a separate action with an explicit code-sharing checkbox for each run. You can try deterministic code search under **Plan a change** without connecting a model.

If you start Studio with `GUARDGO_MODEL_API_KEY` set, Studio can use that credential for `http://127.0.0.1:8000/v1`. Set `GUARDGO_STUDIO_MODEL_ENDPOINT` in the same terminal to bind the credential to a different trusted loopback base. Entering a different endpoint in the browser does not forward the environment credential to it.

## 3. Ask for architecture advice

Run this from your project. You can also use `--root /path/to/project`.

```sh
guardgo brain --provider openai --model LFM3-1.7B-MLX-4bit > advice.json
```

Open `advice.json` and inspect `summary`, `suggestions[].evidence` and `uncertainty`. The client sends bounded repository metadata and asks for structured JSON. The CLI validates the output, including evidence paths, before printing a report. A valid report has `review_required: true`. A malformed response or unsupported claim fails the command. Model output never approves a policy.

## 4. Search for reusable code

```sh
guardgo similar --provider openai --model embeddinggemma-300m-4bit \
  --query 'calculate a discounted sale price' --limit 24
```

By default, the embedder receives the query and candidate symbol names and paths. For a deliberate comparison of function bodies, opt in explicitly.

```sh
guardgo duplicates --provider openai --model embeddinggemma-300m-4bit \
  --include-code --limit 24 --threshold 0.85
```

Similarity is a lead for human review. Two functions can look similar and have different behavior.

## 5. Reproduce the live test

From a GoGuardian source checkout with Go, Git and Python 3 installed and oMLX already running:

```sh
make build
GUARDGO_BIN="$PWD/bin/guardgo" CHAT_MODEL=LFM3-1.7B-MLX-4bit \
  EMBED_MODEL=embeddinggemma-300m-4bit ./scripts/test-local-model.sh
```

The script generates a disposable Go project and checks discovery, validated chat output, two ranked symbols and one compared function pair. It never installs weights or sends your repository. Set `MODEL_ENDPOINT` to override the default oMLX address. CI uses local HTTP fixtures so a public runner requires neither credentials nor a GPU.

## Other servers and troubleshooting

| What you see | What to check |
|---|---|
| Connection refused | Start the server and verify its local port. An origin without a path expands to `/v1` for the OpenAI-compatible provider. |
| HTTP 401 or 403 | Set the local server's bearer token in `GUARDGO_MODEL_API_KEY`. |
| Empty model list or model unavailable | Load or download a compatible model in the server. Copy the exact ID returned by `guardgo models`. |
| Chat works, search fails | Select an embedding model and verify that the server supports `POST /v1/embeddings` with an array of inputs. |
| Invalid JSON, unsupported evidence or missing fields | Use a model/server with structured-output support. GoGuardian requests a JSON schema and can fall back to JSON-object mode when the server rejects the format. In both cases the CLI still checks the result. |

Other **local OpenAI-compatible** services can use the same commands with their own base URL. Discovery uses `GET /models`, advice uses `POST /chat/completions`, and search uses `POST /embeddings` under that base. Remote hosts, proxy forwarding by the client and HTTP redirects are refused. Configure the local server itself to keep data local. For native Ollama, omit `--provider` or use `--provider ollama` with a locally installed Ollama model.
