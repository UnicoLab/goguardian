---
title: Visual rule editors
weight: 18
description: Try a filename convention, connect your code layers, and see the result on your project.
---

In Studio, open **All capabilities**. Search for the thing you want to change, or choose a group. You can go there directly from a project folder with `guardgo studio --view workbench`.

![Studio capability browser with visual editors grouped by goal](../../../images/studio-capabilities.png)

## Try a filename

1. Open **Filename conventions → Add rule**. Select **lowercase_with_underscores.ext**.
2. Open **Try an example**. Enter each filename below to read its result.
3. Pick the files to check and write the message authors should see. Choose **Keep in draft**, then **Test draft**.

| Example filename | Result |
|---|---|
| `BookPrice.py` | ❌ The capitals break the selected convention. |
| `book_price.py` | ✅ The lowercase name and underscore match. |

**Save draft** lets you come back later. **Use for this project** makes the rules active. A draft can be edited without changing your project files.

## Connect two code layers

Open **Architecture boundaries**. Read across the row of the layer doing the importing. For example, allowing **app → domain** lets the application use domain code. The reverse direction has its own cell. Click **Yes** to allow a direction or **No** to block it. **Undo last change** restores your previous choice.

![Import permissions shown as a grid of named layers](../../../images/studio-architecture-matrix.png)

## Find the right tool

| What you want to do | Where to go |
|---|---|
| Draw required files and folders | **Folder structure** |
| Give every feature folder the same files or contents | **Repeated components** |
| Set file size and complexity limits | **Code quality limits** |
| Set up source languages, import rules or Go safeguards | **Code & architecture** |
| Write standards and link test evidence | **Team & tests** |
| Check staged changes or download a report | **Review a Git change** |
| Set an agent’s scope or prepare a signed delivery | **Agent and release workflows** |
| Search existing code or try a local model | **Project tools** |

The portable editor can export your draft. Live Studio checks the files on your computer. Independent test execution and signing take place in the trusted runner or signing environment.
