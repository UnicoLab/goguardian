#!/usr/bin/env bash
# Real inference on a disposable two-file Go project. No model download.
set -euo pipefail
: "${CHAT_MODEL:?Set CHAT_MODEL to a chat model ID from guardgo models}"
: "${EMBED_MODEL:?Set EMBED_MODEL to an embedding model ID from guardgo models}"
engine=${GUARDGO_BIN:-guardgo}
endpoint=${MODEL_ENDPOINT:-http://127.0.0.1:8000/v1}
args=(--provider openai --endpoint "$endpoint")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
repo="$tmp/catalog"
mkdir -p "$repo/internal/prices"
printf 'module example.com/catalog\n\ngo 1.23\n' > "$repo/go.mod"
cat > "$repo/internal/prices/price.go" <<'GO'
package prices

func SalePrice(price, discount int) int {
	return price - price * discount / 100
}

func DiscountedPrice(price, percent int) int {
	return price - price * percent / 100
}
GO
git -C "$repo" init -q
"$engine" models "${args[@]}" > "$tmp/models.json"
python3 - "$tmp/models.json" "$CHAT_MODEL" "$EMBED_MODEL" <<'PY'
import json, sys
ids = json.load(open(sys.argv[1]))
for model in sys.argv[2:]:
    if model not in ids: raise SystemExit(f"Model unavailable: {model}")
PY
"$engine" brain --root "$repo" "${args[@]}" --model "$CHAT_MODEL" > "$tmp/advice.json"
"$engine" similar --root "$repo" "${args[@]}" --model "$EMBED_MODEL" --query 'calculate a discounted sale price' > "$tmp/reuse.json"
"$engine" duplicates --root "$repo" "${args[@]}" --model "$EMBED_MODEL" --include-code --min-nodes 1 --threshold 0 > "$tmp/pairs.json"
python3 - "$tmp" <<'PY'
import json, sys
from pathlib import Path
out = Path(sys.argv[1])
advice, hits, duplicates = (json.loads((out / f).read_text()) for f in ('advice.json', 'reuse.json', 'pairs.json'))
assert advice['summary'].strip() and advice['review_required'] is True, advice
assert len(hits) == 2 and len(duplicates['pairs']) == 1, (hits, duplicates)
print('PASS · architecture report validated · 2 ranked symbols · 1 embedding pair')
PY
