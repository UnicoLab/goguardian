---
title: Your first check
weight: 5
description: Check a folder, try one rule, and see the result change.
---

Open a terminal in a project you know. This walkthrough needs only the `guardgo` executable. [Install it once]({{< relref "/docs/start/installation" >}}) if you haven’t already.

## 1. Check what’s here

```sh
guardgo check
```

Look at the last line. **PASS** means the configured error-level rules passed. If you see a finding, the line above it names the file and suggests a fix. On the first run, GoGuardian chooses starter rules for this folder and leaves your files alone.

## 2. Try one rule in Studio

```sh
guardgo studio
```

Your browser opens. Choose **Add a rule → Require a file**. Enter `CONTRIBUTING.md`, then **Add to draft → Test draft**.

- If the file is missing, **Results** shows its name. Create the file in your editor and click **Test draft** again. The finding disappears.
- If the file already exists, you have already satisfied the rule. Use **Rule composer** to try a different filename.

## 3. Keep the change

**Save draft** keeps your work for next time. When you want everyone’s checks to use the rule, choose **Project files → Use as project policy**. Commit the resulting `.guardgo.json` with your usual Git workflow.

That’s the whole setup. Close Studio with **Ctrl+C** in the terminal when you’re done.

**Want a report to share?** Run `guardgo report --open`. GoGuardian names the file and prints its location. [See the everyday commands]({{< relref "/docs/start/everyday" >}}) when you need something else.
