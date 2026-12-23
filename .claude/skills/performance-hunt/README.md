# Performance Hunt v3 for Claude Code

Extract the ZIP into the repository root or home directory, including .claude. It can coexist with /bug-hunt. Requires Git, Python 3.9+, project test and benchmark tooling and access to isolated worktrees. No settings changes are required.

| Command | Behavior |
| --- | --- |
| /performance-hunt | Three investigators and up to three optimizers |
| /performance-hunt 6 2 src/orders | Six investigators, two optimizer slots, orders scope |
| /performance-hunt 4 git-diff --mode=audit | Measure changed behavior and show the plan in the console |
| /performance-hunt 5 3 . --branch=performance-review | Publish each verified optimization to the specified branch |

Fix mode commits and pushes every verified optimization immediately, before the final repository-wide checks. Use audit mode for measurement only. Benchmarks must demonstrate a reproducible violation against a defensible target. Timing comparisons require isolated resources. The included Python helpers manage concurrent reports and compare paired measurements. Claude Code coordinates the workers and Git commands.

The temporary performance-progress file contains one checkbox per measured issue. After successful full validation the coordinator deletes it and pushes the deletion. Incomplete runs retain it for recovery. Completed audits retain proof patches before deleting the temporary file locally. Regression tests and benchmarks remain in the project after successful fixes.

## Final console output

Each run ends with a console-only report covering findings by priority, optimized and outstanding counts, individual causes and changes, verification evidence, baseline and final checks, publication status and cleanup. Audits, empty runs and blocked runs also receive a summary. No report file is created.

## Scheduling

Baseline checks overlap discovery. Independent review starts as proofs arrive. Planning follows completed discovery and review. A dependency queue assigns independent work to reusable, isolated Git worktrees. Each fix runs its own proof and affected checks before immediate publication. The full suite runs at baseline and final validation, with additional runs for uncertain impact, required checks or corrections. Select budgets, representative workloads and controls up front. Schedule timed measurements separately under references/measurement.md. Never time a benchmark alongside a competing suite, build or agent load on the same host.
