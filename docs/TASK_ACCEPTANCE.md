# Protected task acceptance

The task manifest is an independent acceptance contract. It specifies approved paths, forbidden paths, required changes, maximum changed files, required test IDs, public Ed25519 key and maximum evidence age. Example: [task.example.json](../integrations/tasks/task.example.json). Put the approved contract on a protected target branch under `.guardgo/tasks/`. The agent must not own that branch, the test harness, signing key or required CI configuration.

## 🧾 Follow the evidence

| Who | Produces | What the next step checks |
|---|---|---|
| Maintainer | Approved policy and task manifest | Required paths, tests and trusted public key. |
| Isolated test runner | Test results and log hashes | The signer authenticates the runner and the exact checkout. |
| Independent signer | Signed evidence | CI verifies the signature and its task, policy, base and candidate identities. |
| CI | Acceptance verdict | A reviewer can inspect any scope violation or missing test ID. |

For example, a passing test result for a previous commit belongs to that earlier commit. The submitted commit needs its own evidence.

## Prepare a task

```sh
# Maintainer: separate from candidate repo, keep key secret.
guardgo keygen --key /secure/task-private.key > /secure/task-public.key
# Put only the public key in the reviewed task manifest; commit it to approved branch.
# Task IDs might be hidden-acceptance, contract-tests, or performance-budget.

# Agent: read-only planning and preflight.
guardgo plan --query 'implement new domain feature'
guardgo preflight --policy-ref "$APPROVED_SHA" \
  --task .guardgo/tasks/feature-001.json --file internal/domain/feature.go
```

The preflight gate checks intended paths; Claude's supported edit events can use `pre-edit-hook`. It is not a filesystem sandbox or a universal guard on shell commands. `accept` independently checks the exact candidate commit's changes against the contract and executes the full static guard with the trusted policy. It rejects a modified task, forbidden/out-of-scope change, missing required change, too many changes, architecture errors, or missing/invalid test evidence. A required change means the path appears in the diff (including deletion); add stronger test invariants where needed.

## Independent tests, no self-attestation

The trusted runner builds/tests the exact candidate in an isolated environment, with acceptance tests outside the candidate repo. The example `integrations/tasks/run-isolated.sh` uses a pre-pulled digest-pinned image, read-only snapshot and trusted harness mounts, no network/credentials/socket, dropped capabilities, resource/time limits, nonroot user and temporary scratch. The trusted harness is responsible for running genuine independent tests, not trusting candidate exit code alone. It can copy the source to scratch for compilation. Use stronger VM isolation for adversarial workloads. Docker is not a complete security boundary. The example uses `git archive`; enforce trusted export attributes and use independently verified snapshot extraction if exact archive content is critical.

Example runner interface: `/trusted-tests/acceptance.sh <test-id>` exits nonzero for failure; expected test source and fixtures live outside candidate control. Store immutable logs and result hashes. The runner must have no signing key. An independent signer verifies logs, runner identity and exact checkout before signing. `attest` signs supplied results, **does not run tests or prove that someone actually ran them**. Results are not trusted because they came from the agent or candidate CI.

```sh
# Trusted runner (no signing key), Linux with Docker and a trusted image/harness:
./integrations/tasks/run-isolated.sh /path/to/repo "$HEAD_SHA" \
  /trusted/tests 'registry/image@sha256:<digest>' /trusted/output \
  hidden-acceptance contracts performance

# Independent signing service after verifying the runner outputs:
guardgo attest --root /path/to/repo --task .guardgo/tasks/feature-001.json \
  --policy-ref "$APPROVED_SHA" --base "$BASE_SHA" --head "$HEAD_SHA" \
  --results /trusted/output/results.json --key /secure/task-private.key \
  > /trusted/evidence.json

# Required CI gate, trusted immutable SHAs and independently sourced evidence:
guardgo accept --root /path/to/repo --task .guardgo/tasks/feature-001.json \
  --policy-ref "$APPROVED_SHA" --base "$BASE_SHA" --head "$HEAD_SHA" \
  --evidence /trusted/evidence.json
```

Evidence is domain-separated Ed25519 signature over a canonical Go JSON record containing the exact task-file and approved policy SHA-256, full base and head commit IDs, timestamp, test IDs, pass statuses and log SHA-256 hashes. It rejects tampering, replay to different commits/task, missing IDs, duplicate IDs, failed tests and expired/future evidence. The verifier checks the signature and record, not log contents. Preserve and verify logs in trusted CI; use separate keys for task evidence and releases. Keep the public key and immutable policy under independent governance. The artifact includes a workflow command example, not a deployed service.

## Project-wide mandatory checks

Policies may declare `validation_checks`. Every approved task must include every such ID in `required_tests`; omission blocks acceptance and attestation. For such policies `attest --results` requires a receipt with version 1, exact base/head SHAs, `policy_sha256` of the approved policy bytes, and results array. Use `run-checks` in an independently isolated runner, or have the trusted CI orchestrator construct the bound receipt from authenticated independent results. The legacy Docker runner above emits an unbound array suitable only when no project checks are configured. Never sign a candidate-generated receipt without validating its provenance. `attest` binds signatures to policy bytes; older signed evidence must be re-attested. See [engineering standards](ENGINEERING_STANDARDS.md).
