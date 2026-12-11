# Check an agent’s delivery

[Try the sample flow in your browser](https://unicolab.github.io/goguardian/versions/v1.2.1-docs.1/demo/policy-studio.html#flow), or open **Delivery flow** in your local Studio. Follow the green Yes branch from the commit to **Allow delivery**. A dashed No branch leads to **Hold delivery**. Click a node to inspect or change its connections.

![The Studio delivery map branching from a pull request decision to Allow or Hold](../site/static/images/delivery-flow.png)

| Stage | Example | Read it in |
|---|---|---|
| 🧪 Practice | Turn off the sample pull request fact. The trace ends at **Hold delivery**. | Studio’s **Try a delivery scenario** panel. |
| 🔀 Before merge | GitHub verifies the submitted commit, matching open PR and target policy. | The **Project policy** job. |
| 🧾 After merge | The recorded merge SHA and merger match the actual result. | The **Audit merged delivery** job. |

## Try a failure first

1. Under **Try a delivery scenario**, clear **Pull request opened** and choose **Run simulation**.
2. The trace stops at the pull-request decision. Turn it back on and run again.
3. Select the commit node. Choose **Ready for review → Insert decision**. Turn off the corresponding sample fact. The new decision holds the delivery until the PR is out of draft.
4. Save the draft. Choose **Use as project policy** when you want these decisions to apply. In a team repository, review the policy change on the trusted target branch.

You can also require a GitHub account on the commit, pull-request or merge node, or insert a **Commit signature verified** decision. Studio checks the connections before saving. Cycles, missing nodes, and routes that skip required evidence are rejected.

## Turn the real gate on

Run **`guardgo setup --ci`**, then [enable the generated workflow](PROJECT_CI.md). Make **Project policy** a required check in GitHub to block merging a failed delivery. **Audit merged delivery** runs afterwards and records the actual merge result.

| Question | What the real check reads |
|---|---|
| Did someone commit the change? | The exact submitted Git object and GitHub’s linked commit author and committer. An account condition on this node checks the committer. |
| Was a pull request opened? | A GitHub PR in the expected base repository whose head equals the submitted SHA. The report names its opener. |
| Does the code follow the project’s rules? | The approved target revision supplies the policy. The checker reads the candidate commit and reports file, code and architecture findings. |
| Did the merge happen? | The after-merge audit matches the actual merge SHA and records the account GitHub lists as the merger. |

The default before-merge route requires a commit, a matching open PR and passing project rules. The after-merge route also requires a verified merge. An unreadable policy, ambiguous PR, or GitHub API failure cannot authorize delivery. The optional signature decision checks GitHub’s verification of the submitted commit.

## Read the report

In a checkout of a submitted PR, run:

```sh
guardgo delivery
```

The terminal prints the decision path. The full report goes to **`.guardgo/local/delivery.json`**. Open **Studio → Delivery flow → Show last delivery report** to read the saved trace. In Actions, download the **delivery-before-merge** or **delivery-after-merge** artifact from the run, including failed runs.

For a private repository, export a read-only `GH_TOKEN` or `GITHUB_TOKEN` with repository contents and pull request access. If more than one PR matches, pass `--pr NUMBER`. A regular GitHub merge commit can be audited locally with `guardgo delivery --phase after` at the merged revision. For squashes or rebases, supply the independently recorded pre-merge base with `--policy-ref BASE_SHA`. The workflow passes the event’s target revision.

## Know what passed

A practice trace uses the sample facts you selected. The CLI and CI obtain their own evidence. A downloaded JSON report is a record of a run. GitHub account attribution alone cannot prove which person or AI process wrote the code. Passing the delivery gate also leaves external tests, deployment and [signed task acceptance](TASK_ACCEPTANCE.md) separate.

This integration reads pull requests from GitHub.com and never commits, opens a PR or merges one on an agent’s behalf. Teams that must defend against edits to the workflow itself should enforce the check independently, for example with an organization-required workflow controlled outside the candidate branch.


## See it running on GoGuardian

[Pull request #5](https://github.com/UnicoLab/goguardian/pull/5) enabled the gate in this repository. Open its [before-merge check](https://github.com/UnicoLab/goguardian/actions/runs/48418913049) or [after-merge audit](https://github.com/UnicoLab/goguardian/actions/runs/48419468386) to inspect the recorded decisions.

This repository requires **Project policy** alongside CI, documentation and package installation checks. It also protects its own policy file. A deliberate change to that protected policy needs a separately authorized maintainer promotion. Changing the candidate’s copy cannot approve itself.
