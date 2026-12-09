---
title: Your first repository
weight: 20
---

This tutorial starts with a local repository and a trusted GoGuardian executable. It does not publish anything, install hooks automatically or approve a policy.

## 1. Install the engine

From the GoGuardian source checkout:

```bash
make install
export PATH="$(go env GOPATH)/bin:$PATH"
guardgo version
```

Or install the matching native archive from your authorized release channel. See [installation]({{< relref "/docs/start/installation" >}}). Go 1.23+ is required for a source build, not for executing the native binary.

## 2. Discover and choose a draft

From your target repository:

```bash
scratch=$(mktemp -d)
guardgo inspect > "$scratch/inventory.json"
guardgo packs
guardgo onboard --deep=false --out "$scratch/draft.guardgo.json"
```

`--deep=false` makes onboarding work without Python or TypeScript parser runtimes. For native Python/TS rules, set up the [trusted adapters]({{< relref "/docs/reference/native-analysis" >}}) and rerun onboarding with the appropriate explicit packs. Suggested conventions are hypotheses, not mandatory rules.

## 3. Customize it in Policy Studio

```bash
guardgo studio --config "$scratch/draft.guardgo.json" > "$scratch/studio.html"
```

Open the HTML file locally. Choose relevant packs, inspect scopes and alternatives, customize thresholds and component contracts. Export the draft as a new JSON file; do not overwrite the approved policy accidentally. The editor is a local draft tool. The CLI remains the authoritative schema validator.

```bash
# Replace this with the actual exported file path if you changed the draft.
exported="$scratch/draft.guardgo.json"
guardgo validate-policy --config "$exported"
guardgo doctor --config "$exported"
```

The readiness check may report missing executables. Configure independently trusted runtimes/tools before activating the corresponding checks.

## 4. Review the existing code

```bash
guardgo review --config "$exported" --static-only \
  --format html > "$scratch/review.html"
```

Exit code 1 means configured blocking findings were detected. Open the report to see active violations, waived findings and pending independent obligations. An initial static audit does not check change integrity, execute external validation commands or approve the task.

## 5. Approve and protect the constitution

After maintainer review, copy the approved draft into `.guardgo.json` **only if creating a new policy**. In an existing repository, review a diff rather than overwriting. Commit the reviewed policy from your trusted branch; protect policy, workflow, test and dependency files. Keep the validator and parser toolchain independently controlled.

```bash
guardgo standards > "$scratch/approved-standards.md"
guardgo plan --query 'Add a research agent'
```

Merge generated guidance into agent instructions after review. Guidance does not itself enforce the policy.

## 6. Verify each change independently

During development run `guardgo check --changed`; before commit use `guardgo check --staged --policy-ref HEAD`. Local hooks provide immediate feedback, not a security boundary.

In trusted CI, use the actual approved immutable policy, candidate and base commit SHAs:

```bash
guardgo check --head "$HEAD_SHA" --base "$BASE_SHA" \
  --policy-ref "$APPROVED_SHA"
```

Then use an independent runner and signed evidence for the [final task acceptance gate]({{< relref "/docs/guides/task-acceptance" >}}). A static pass alone is not a definition of done.

[Next: define your engineering standards]({{< relref "/docs/guides/engineering-standards" >}})
