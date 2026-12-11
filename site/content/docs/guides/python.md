---
title: Use GoGuardian with Ruff
weight: 3
description: Check Python source and project structure with a small Bookshop example.
---

**Ruff** checks Python code. **GoGuardian** checks the rules you choose for the project. In this example, a clean Python file passes Ruff while a missing contributor guide fails GoGuardian.

## 📦 Install both tools

In a Python 3.11+ virtual environment, run `python -m pip install ruff goguardian`. In a uv project, use `uv add --dev ruff goguardian` and prefix the commands below with `uv run`.

## 🧪 Try two independent checks

Create a new folder and save these two files inside it.

**`price.py`**

```python
def total(price: int, quantity: int) -> int:
    return price * quantity
```

**`.guardgo.json`**

```json
{
  "version": 1,
  "project": "Bookshop",
  "required_paths": ["CONTRIBUTING.md"]
}
```

Run each command in that folder.

| Command | First result | What changes it |
|---|---|---|
| `ruff check .` | `All checks passed!` with Ruff’s default rules. | Try adding an unused `import math` to `price.py`. |
| `guardgo check` | `ARCH.REQUIRED_PATH` names `CONTRIBUTING.md`. | Create that file and describe how to run the two checks. |

## 🔀 Share it with the team

Commit the reviewed `.guardgo.json`. If you use uv, also commit the dependency and lockfile changes. Keep Ruff in your lint job. Run `guardgo setup --ci` to generate the GoGuardian pull request check. [GitHub Actions setup]({{< relref "/docs/guides/project-ci" >}})

Want every feature to have a test or a README? [Define a component contract]({{< relref "/docs/guides/component-contracts" >}}). For the Python import and API checks, [set up native analysis]({{< relref "/docs/reference/native-analysis" >}}).
