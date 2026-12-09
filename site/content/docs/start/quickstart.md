---
title: Your first policy and review
weight: 20
---

In this tutorial you will require a contributor guide, see the finding in a browser, and make it disappear. You can try the [interactive sample]({{< relref "/showcase" >}}) before installing anything.

## 1. Install the CLI

Download a native binary using the [platform guide]({{< relref "/docs/start/installation" >}}), or install from source with Go 1.23+.

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.0.0
export PATH="$(go env GOPATH)/bin:$PATH"
guardgo version
```

Expect `1.0.0`. The following shell commands use macOS or Linux. Windows users can follow the same browser steps with their native executable.

## 2. Create a disposable repository

```sh
work=$(mktemp -d)
mkdir "$work/sample"
cd "$work/sample"
git init -q
printf '# Catalog\n' > README.md
git add README.md
guardgo studio --open
```

Choose **Require a file**, enter `CONTRIBUTING.md`, then **Add to draft**. Open **File rules** to inspect the result. Choose **Download draft JSON**. Set the path below to the file your browser saved.

```sh
draft="$HOME/Downloads/draft.guardgo.json"
guardgo validate-policy --config "$draft"
```

**Working over SSH?** Run `guardgo tui --out "$work/draft.guardgo.json"` instead. Press Enter on **Require a file**, type `CONTRIBUTING.md`, then Enter. Press **e**, Enter, then **q**. Set `draft="$work/draft.guardgo.json"` for the next step.

## 3. Read the finding

```sh
guardgo review --config "$draft" --static-only --format html > "$work/review.html"
```

Expect exit code **1** because the required file is missing. Open `review.html` from the directory in `$work`. In **Remediation queue**, search for `CONTRIBUTING.md` and read the suggested fix.

## 4. Fix and rerun

```sh
printf '# Contributing\n\nRun the test suite before opening a change.\n' > CONTRIBUTING.md
git add CONTRIBUTING.md
guardgo review --config "$draft" --static-only --format html > "$work/review.html"
```

Refresh the browser. The missing-file finding should be gone. A static pass describes the configured checks for this snapshot. Independent validation obligations, if configured, still require evidence.

## 5. Take it to your project

Run `guardgo studio --open` or `guardgo tui` from your actual checkout. Use [guided forms]({{< relref "/docs/start/workspaces" >}}) to add a pack or standard. Independently review the draft before committing it as `.guardgo.json`. For an existing policy, inspect the changes with `guardgo policy-diff` first.

Continue with [language recipes]({{< relref "/docs/guides/recipes" >}}), [a local oMLX model]({{< relref "/docs/guides/local-models" >}}), or [an independent CI gate]({{< relref "/docs/guides/task-acceptance" >}}).
