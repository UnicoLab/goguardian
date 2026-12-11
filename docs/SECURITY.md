# What to trust when running a check

Use the local editor for feedback. For a required merge decision, run a reviewed checker in independent CI with the approved policy and the exact candidate commit.

## 🔒 Who controls each input?

| Input | Trusted owner | Example |
|---|---|---|
| Policy, baseline and task | Maintainers of the protected target branch | Read the approved revision with `--policy-ref APPROVED_SHA`. |
| Candidate files | Contributor under review | Select them with `--head CANDIDATE_SHA` and compare to the intended `--base`. |
| Checker, parsers and CI workflow | The team operating the gate | Install trusted tools outside the candidate checkout. |
| Test harness and runner | Independent test operator | Run behavioral checks in an isolated environment without signing credentials. |
| Signing key | Independent signer | Authenticate the receipt and checkout before signing. |

`--changed` limits coverage and `--static-only` omits change-integrity checks. A local hook can be disabled. Set branch protections and require the independently controlled check for decisions about merging. [Git and CI integrations](INTEGRATION.md)

## What a result establishes

- **Policy checks** validate strict JSON fields and compare the selected files. Test integrity checks compare contents. The reviewer still evaluates whether the tests exercise the right behavior.
- **Exceptions** bind a finding fingerprint to a reason and expiry date. System errors and protected-path diagnostics require correction or an independently approved policy change.
- **Code analysis** reads source as data using bounded parsers. Dynamic imports, reflection, complex module resolution and runtime behavior need additional evidence. Explicit plugins run trusted, digest-pinned executables. Use reviewed parsers and resource isolation. [Adapter scope](NATIVE_ANALYSIS.md)
- **Task acceptance** checks scope, commit identities and signed evidence. The signer is responsible for authenticating the runner and logs before signing. [Task acceptance](TASK_ACCEPTANCE.md)

## Standards and validation checks

The explicit `run-checks` command can execute candidate code. Supply an ephemeral external runner with read-only trusted inputs, resource and network controls, and independent tests. The `--isolated-runner` flag records the operator's acknowledgement. Isolation comes from the runner. Run the signing step separately with its own credentials.

A signed receipt binds approved policy bytes, mandatory test IDs and the selected commits. A static API match can be unreachable in a running application. Use behavioral tests when the requirement concerns runtime behavior. The sample Docker runner is an integration example that each operator should validate in their own environment.

## Local Studio

Studio serves a private URL on a random loopback port and verifies the host, origin and request headers. Keep the session link private. Testing a draft reads the selected workspace. Saving, applying a policy and generating CI are explicit file actions. Portable HTML stays offline. Independent test execution and executable analysis plugins belong in a trusted runner or CLI environment.

## Local models and agents

Model advice is opt-in. The client calls loopback services with proxies and redirects disabled. Check the local service's own forwarding configuration. A metadata prompt can include sensitive filenames and symbol names. `--include-code` also sends bounded source text. Embedding comparisons examine up to 128 functions. Treat suggestions as leads for review.

The stdio MCP server pins the project, policy and base at startup. It exposes read-only tools for planning and checking. Its tested methods are initialization, ping, tool listing and tool calls for protocol versions 2024-11-05, 2025-03-26, 2025-06-18 and 2025-11-25. Installed agent clients need their own integration tests.

[Verify a downloaded release](DISTRIBUTION.md) · [Test coverage and limits](TEST_REPORT.md) · [MIT license](https://github.com/UnicoLab/goguardian/blob/v1.2.1/LICENSE)
