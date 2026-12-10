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

Your browser opens. In the guided preview, **Overview → View all rules** shows which rules are in use. Choose **Set up a rule → Require a file**. Enter `CONTRIBUTING.md`, choose **Continue to test**, then **Run test**. If you have published v1.1.1, the equivalent controls are **Add a rule → Require a file → Add to draft → Test draft**.

On a Mac, you can also type `guardgo studio --root ` in Terminal, drag your project’s folder from Finder into that window, and press Return. Pick the project itself so Studio only reads the workspace you intend to check.

- If the file is missing, the result names it. Create the file and test again to clear the finding.
- If the file already exists, try a different filename to see how a missing file is reported.

![The guided setup screen lets you choose a rule and enter a filename](../../../images/studio-guided-setup.png)

### Try the folder tree

In the local preview, open **Folder structure** and select **Use a template → Documentation → Add layout**. Choose **Check structure** to see which paths already exist. You can rename items, move a branch, or pick files from your project. These edits change your draft. Create any missing files in your editor.

![Studio folder tree showing the expected layout and checks for missing files](../../../images/studio-folder-structure.png)

Looking for a different check? In the local preview, **All capabilities** lets you search for a goal like “filenames” or “imports.” [Try a visual editor]({{< relref "/docs/start/visual-editors" >}}) when you are ready.

## 3. Keep the change

**Save draft for later** keeps your work for next time. **Use for this project** updates the project policy. Commit the resulting `.guardgo.json` with your usual Git workflow to share it.

That’s the whole setup. Close Studio with **Ctrl+C** in the terminal when you’re done.

**Want a report to share?** Run `guardgo report --open`. GoGuardian names the file and prints its location. [See the everyday commands]({{< relref "/docs/start/everyday" >}}) when you need something else.
