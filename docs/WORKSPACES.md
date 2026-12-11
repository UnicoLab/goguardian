# Get started in Studio

Run **`guardgo studio`** in your project and keep the terminal window open. The browser connects to the checker on your computer.

| What you came to do | Go straight there |
|---|---|
| 🧪 Test one new rule | [Guided setup](#try-one-rule) |
| 📁 Require a file or a whole layout | [Folder structure](#design-a-folder-structure) |
| 🎛️ Edit naming, imports or repeated components | [Visual editors](#try-the-visual-editors) |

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

## Design a folder structure

Open **Folder structure** in Studio, or run `guardgo studio --view structure` in your project to go straight there. The tree shows the files and folders your draft requires. Editing it leaves the actual project files untouched.

![Bookshop folder tree with required files and the structure check](../site/static/images/studio-folder-structure.png)

1. Select **Project root → New folder** and name it `docs`.
2. With `docs` selected, choose **New file**, name it `README.md`, and select **Check structure**.
3. If the file is missing, create `docs/README.md` in your editor and check again. Choose **Save draft** to keep your rules. Use **Save, import & CI → Use as project policy** when you want project checks to enforce them.

To start faster, **Pick from project** lets you select existing files and folders by name. **Use a template** previews a documentation layout, a source-and-tests layout, or a Go command. **Paste my paths** accepts one project-relative path per line. End a folder path with `/`.

Select an item to rename it, drag a branch onto a folder to move it, or use **Move…** from the details panel. **Undo** restores the last draft edit. Existing wildcard rules stay under **Other path patterns**. Moving a tree branch leaves those patterns and other policy sections unchanged.

A required folder needs at least one regular, non-ignored file anywhere inside it. Git does not track empty directories. A committed `.gitkeep` can satisfy the rule. Names like `routes/[id]/page.ts` are treated literally.

**Want the same file in every feature?** Select the parent folder, choose **Require a file in every subfolder**, and enter a filename such as `HANDOFF.md`. The preview shows the rule in plain language. **Run test** checks for a nonempty file in each matching child folder. Turn on **Also require at least one matching folder** if an empty group should fail. Use **Test all draft rules** to check repeated layouts alongside the rest of the policy.

The tree saves ordinary policy rules. Commit the reviewed policy to run the same structure check in CI.

## Try the visual editors

Choose **All capabilities**. Start with a goal or search for something familiar, like `filenames`, `imports` or `test`. To open this screen directly in a project, run `guardgo studio --view workbench`.

### Try a filename convention

1. Choose **Filename conventions → Add rule** and select **lowercase_with_underscores.ext**.
2. Open **Try an example**. `BookPrice.py` fails the convention. `book_price.py` matches.
3. Pick the files to check, enter a message for the author, then choose **Keep in draft → Test draft**. Use **Save draft** to return to the experiment later.

### Connect two layers

In **Architecture boundaries**, find the importing layer’s row and the target layer’s column. Select the cell to switch between **Yes** and **No**. Each direction is independent. **Undo last change** restores the previous choice.

To add a layer, name it and use **Pick from project** to select a folder. Go projects use their module path. For another language, select its parser under **Language analysis**.

![The layer grid showing which parts of the bookshop may import each other](../site/static/images/studio-architecture-matrix.png)

| When you want to… | Open this capability | Try this first |
|---|---|---|
| Keep unwanted text out | **Unwanted text** or **Text added in Git** | Type literal text, then try it on an example. Use a Git comparison for added text. |
| Keep components consistent | **Repeated components** | Start with **README in each feature**. Add alternatives, content requirements or exceptions to the folder scope. |
| Set limits on size or complexity | **Code quality limits** | Select **Start with warnings** and adjust one limit. |
| Specify how Go, Python or TypeScript is checked | **Language analysis** or **Go checks** | Select the language and turn on the checks you need. **Blocked imports** and **Go call restrictions** let you describe exceptions by path. |
| Turn an instruction into an enforceable rule | **Engineering standards** | Choose guidance, a static check or independent evidence. For static checks, select the language and add conditions for imports, calls or JSX. |
| Require tests | **Independent tests** | Select a command preset. Add one argument per chip and move it left if needed. Studio records the obligation. A trusted runner supplies the result. |
| Make a narrow exception | **Test results → Create an exception** | Select an eligible finding, explain why, and choose an expiry date. The exact fingerprint is filled in for you. |
| Check a commit or staged changes | **Review a Git change** | Choose staged files or a specific commit and select a base. Use **Create a report to download** for a static working-file report. |
| Give an agent a task | **Agent and release workflows → Design an agent task** | Pick allowed paths and try a few sample changed files. Download the task to review and commit. The real gate needs the actual changes and any required signed evidence. |
| Find code or check a local model | **Plan a change** or **Local model assistant** | Search symbols by name or list models on your local server. [Model setup](LOCAL_MODELS.md#use-a-local-model-in-studio) explains when metadata or code is sent. |

Every visual policy editor changes the same draft. **Rules in use → My draft** lets you find a rule and return to its editor. **Use for this project** remains the step that enables the policy for future checks. The task and fixture builders create separate downloads with their own filenames.

**Working offline?** A portable HTML export includes the visual editors and command forms. It can download a policy, task or fixture plan. Checking real files, testing advanced Go patterns, validating artifacts with the checker, and contacting a local model need live Studio.

**Running CI or signing a release?** Pick the task under **Agent and release workflows**. The form prepares a command for your runner or signing machine. It never requests private key contents or runs test commands in the browser.

## What can I do here?

| What you want | Where to go | What happens |
|---|---|---|
| Design a folder layout | **Folder structure** | Add, move and test expected files and folders in a tree. |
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
