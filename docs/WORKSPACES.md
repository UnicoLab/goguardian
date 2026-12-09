# Get started in Studio

Run **`guardgo studio`** in your project and keep the terminal window open. The browser connects to the checker on your computer.

## What is already set up?

Start on **Overview**. The first card shows the number of rules in use and examples from your project. Choose **View all rules** to search by filename or purpose.

- **In use now** shows the saved project policy. When there is no policy file yet, Studio labels the automatic starter rules.
- **My draft** shows your edits. A saved draft reopens the next time you use Studio. It only changes future project checks when you choose **Use for this project**.
- **Which folder is open?** shows where checks and saves happen. Starting Studio from home opens a temporary playground.

## Try one rule

1. On **Overview**, select **Set up a rule**. Choose **Require a file**, enter `CONTRIBUTING.md`, and select **Continue to test**.
2. Select **Run test**. If the file is missing, Studio shows the filename and suggests a fix. Create it in your editor and select **Test again**.
3. Choose **Save draft for later** to keep experimenting or **Use for this project** to update `.guardgo.json`. Studio asks before applying and backs up the previous policy.

To explore the current configuration without adding a rule, choose **Test current draft** on Overview.

## What can I do here?

| What you want | Where to go | What happens |
|---|---|---|
| Find missing files or code problems | **Guided setup** | A local test checks the files on disk. |
| Protect a file against changes | **Guided setup → Protect an important file** | The rule flags edits during Git comparisons. |
| Require a test command | **Guided setup → Require an external test** | The check stays pending here until a trusted runner supplies evidence. |
| Connect layers or edit existing rules | **Rule map** | Inspect a rule and the paths or checks it refers to. |
| See what would stop an agent delivery | **Agent delivery flow** | Try scenarios with sample facts before configuring CI. |
| Import another team’s policy | **Save, import & CI** | Import YAML or JSON as a draft. Your active policy stays unchanged. |
| Check pull requests | **Save, import & CI → Check pull requests** | Add the workflow, commit it, and configure required checks in GitHub if you want to block merges. |

In a **portable preview** you can explore and export a draft. Open local Studio to test files or save project rules. A saved report describes the files at the time of its scan.

On a phone, use **Go to** to switch views. For a terminal-only editor, run **`guardgo tui`**. If a browser does not open, **`guardgo studio --serve`** prints a private link you can open on the same machine.

[Everyday commands](EVERYDAY.md) lists the locations of drafts, reports and backups.
