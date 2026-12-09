# Check pull requests with GitHub Actions

From your repository, run:

```sh
guardgo setup --ci
```

You get two files. **`.guardgo.json`** contains the rules. **`.github/workflows/guardgo.yml`** tells GitHub when to check them. If you already have a project policy, you can run `guardgo ci` instead.

## Turn it on

1. Review and commit the two files to your default branch. For the initial setup pull request, the target branch needs its policy before it can check other changes.
2. Open a pull request. Look in **Checks → Project policy** for the result.
3. If you want a passing result to be mandatory for merging, add **Project policy** to your repository’s branch rules.

The **Project policy** job runs the [agent delivery flow](DELIVERY.md) on pull requests using the policy on the target branch. It records GitHub evidence and code findings in a downloadable report. **Audit merged delivery** checks the resulting commit after a merge. It also checks pushes to `main` and supports **Run workflow** in Actions. If you use another primary branch, change the push branch in the generated file. Existing workflows are kept. Studio offers the same setup under **Project files → Add GitHub Actions**.

## What runs?

GitHub installs the released checker outside your checkout and analyzes the candidate commit. The job has read-only repository access. Normal tests, deployment and independent signed evidence stay in your existing workflows. Organizations that need the gate itself to be independent of pull-request changes can use the [advanced integration guide](INTEGRATION.md).
