---
title: Your first check
weight: 5
description: See a missing file fail, fix it, and run the same rule again.
---

Make a small Bookshop project require a contributor guide. You’ll see the same rule in the terminal and Studio. [Install GoGuardian]({{< relref "/docs/start/installation" >}}) first.

## 🗂️ Give the project one rule

Create a new folder named `bookshop`, open a terminal there, and save the following as `.guardgo.json`.

```json
{
  "version": 1,
  "project": "Bookshop",
  "required_paths": ["CONTRIBUTING.md"]
}
```

In an existing project, run `guardgo check` to try the automatic starter rules. Use Studio to add a rule to an existing policy.

## 🔎 Run the check

```sh
guardgo check
```

Find this line in the output:

```text
ERROR [ARCH.REQUIRED_PATH] CONTRIBUTING.md:1 — Required repository path is missing.
```

**What to fix.** The policy asks for a real file named `CONTRIBUTING.md` at the project root. Create it in your editor and write a sentence explaining how to run the project’s tests. Run `guardgo check` again.

```text
0 errors | 0 warnings | 0 suppressed
PASS — configured error-level checks passed.
```

## 🎛️ Try a second rule in Studio

```sh
guardgo studio
```

On **Overview**, choose **Set up a rule → Require a file**. Enter `README.md`, choose **Continue to test**, then **Run test**. The result names the missing file.

![Guided setup with a required filename and a Continue to test button](../../../images/studio-guided-setup.png)

- **Save draft for later** keeps the experiment on this computer.
- **Use for this project** updates `.guardgo.json`. Commit that file to share the rule.
- **Ctrl+C** in the terminal closes Studio.

To sketch a full tree, open **Folder structure → Use a template**. For a naming convention or a layer boundary, open **All capabilities**. [Try the visual editors]({{< relref "/docs/start/visual-editors" >}}) · [Check a pull request]({{< relref "/docs/guides/project-ci" >}})
