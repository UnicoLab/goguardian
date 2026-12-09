#!/usr/bin/env bash
# Independent acceptance runner. Run from protected CI, not from candidate code.
# Usage: run-isolated.sh repo commit /trusted/tests image@sha256:... /trusted/output test-id [test-id ...]
set -euo pipefail
[[ $# -ge 6 ]] || { echo 'usage: repo commit trusted-tests pinned-image output-dir test-id...' >&2; exit 2; }
repo=$(cd "$1" && pwd -P); commit=$(git -C "$repo" rev-parse --verify "$2^{commit}"); tests=$(cd "$3" && pwd -P); image=$4; out=$5; shift 5
[[ "$image" =~ @sha256:[0-9a-f]{64}$ ]] || { echo 'image must be digest pinned' >&2; exit 2; }
mkdir -p "$out"; out=$(cd "$out" && pwd -P)
[[ "$tests/acceptance.sh" && -f "$tests/acceptance.sh" ]] || { echo 'missing trusted acceptance.sh' >&2; exit 2; }
case "$tests/" in "$repo/"*) echo 'trusted tests must be outside candidate repository' >&2; exit 2;; esac
case "$out/" in "$repo/"*) echo 'results must be outside candidate repository' >&2; exit 2;; esac
snapshot=$(mktemp -d); trap 'rm -rf "$snapshot"' EXIT
# Use exact commit; export attributes must be trusted/reviewed by the static gate.
git -C "$repo" archive "$commit" | tar -xf - -C "$snapshot"
chmod 0755 "$snapshot"
: > "$out/status.tsv.new"
for id in "$@"; do
  [[ "$id" =~ ^[A-Za-z0-9._-]+$ && "$id" != '.' && "$id" != '..' ]] || { echo 'invalid test id' >&2; exit 2; }
  # The image must already exist locally. The trusted script is the only entrypoint.
  # No credentials/signing key, network, Docker socket or writable host mount.
  status=0
  timeout 300 docker run --rm --pull never --network none --read-only \
    --cap-drop ALL --security-opt no-new-privileges --pids-limit 256 \
    --memory 2g --cpus 2 --user 10001:10001 \
    --tmpfs /tmp:rw,nosuid,nodev,size=1g --tmpfs /work:rw,nosuid,nodev,size=1g \
    -v "$snapshot:/candidate:ro" -v "$tests:/trusted-tests:ro" \
    --workdir /work --entrypoint /bin/sh "$image" /trusted-tests/acceptance.sh "$id" >"$out/$id.log" 2>&1 || status=$?
  printf '%s\t%s\n' "$id" "$status" >> "$out/status.tsv.new"
done
python3 - "$out" <<'PY'
import hashlib,json,pathlib,sys
p=pathlib.Path(sys.argv[1]); rows=[]
for line in (p/'status.tsv.new').read_text().splitlines():
    id,status=line.split('\t');rows.append({'id':id,'passed':status=='0','evidence_sha256':hashlib.sha256((p/f'{id}.log').read_bytes()).hexdigest()})
if len({r['id'] for r in rows}) != len(rows): raise SystemExit('duplicate test id')
(p/'results.json').write_text(json.dumps(rows,indent=2)+'\n')
raise SystemExit(0 if all(r['passed'] for r in rows) else 1)
PY
