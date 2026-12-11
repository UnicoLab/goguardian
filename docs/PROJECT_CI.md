# Check pull requests with GitHub Actions

Set up a check once on the target branch. Each pull request then shows which project rules passed and which file needs attention.

## 🔧 Generate the two files

Run `guardgo setup --ci` in the project root. If you already have a policy, `guardgo ci` generates the workflow. Studio also offers **Save, import & CI → Check pull requests**.

| File | What to review |
|---|---|
| `.guardgo.json` | The project name, file patterns and rules your team wants to enforce. |
| `.github/workflows/guardgo.yml` | The checker version, the push branch (defaults to `main`), and the pull request triggers. |

Review and commit the files. The initial setup needs the approved policy on the target branch before it can check subsequent pull requests. The generator preserves existing workflows.

## 🔀 Follow one pull request

1. **Open a PR.** For example, start with a policy that requires `CONTRIBUTING.md`. A PR removing that file should fail.
2. **Open Checks → Project policy.** GitHub installs the released checker outside the checkout. It reads the target branch’s rules and checks the submitted commit.
3. **Fix the finding.** Restore the missing file and push another commit. The check runs on the new commit.
4. **Require the check** in your repository’s branch rules if a failure should block merging.

| When | Where the result lives |
|---|---|
| Before merge | The **Project policy** job and its `delivery-before-merge` artifact show the decisions and findings. |
| After merge | **Audit merged delivery** checks the resulting commit and records the merger. |
| Push to `main` or manual workflow run | **Project policy** checks the published branch snapshot. |

The workflow reads repository contents and pull requests. Team tests, deployment and signed test evidence use their own jobs. [Explore a delivery trace](DELIVERY.md) · [Configure an independently managed gate](INTEGRATION.md)
