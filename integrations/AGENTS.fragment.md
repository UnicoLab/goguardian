## Mandatory engineering gate (GuardGo)

Before starting a feature, run `guardgo standards --policy-ref HEAD` and `guardgo plan --query "your task"`, then run `guardgo map` and inspect the relevant package boundaries. Follow the trusted project constitution (`.guardgo.json`). Reuse existing interfaces and implementations rather than introducing parallel subsystems.

After editing, run `guardgo check --changed --policy-ref HEAD` and the repository's normal compile, lint, test and benchmark targets. Use `--baseline .guardgo-baseline.json` if the project has an approved baseline. Before declaring completion, run the full GuardGo check and report the exact commands, exit codes, test results and any unresolved violations.

Never modify policies, validator source, workflows, protected benchmarks, dependency manifests, test assertions, test skip directives or baseline files to obtain a passing result. If a valid task requires modifying a protected file or existing test, stop and request a human-reviewed governance change with the reported rule ID, fingerprint and rationale. Do not silently add an exclusion or exception, or bypass hooks. A local pass does not replace independent CI approval.

Use the approved policy as the source for project-specific framework and component rules. `guardgo validation-plan` lists mandatory external checks; static pass does not replace signed independent acceptance evidence. Never run candidate tests in a privileged signing environment.
