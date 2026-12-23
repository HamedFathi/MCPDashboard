# Bug Hunt v6 for Claude Code

Extract the ZIP into the repository root or your home directory. Preserve the hidden .claude folder. Back up customized agent or skill files before replacing them. Requires Git, Python 3.9+, project test dependencies and agent access to the assigned worktrees. Fix mode needs commit and push permissions. No settings file is required. An earlier manually installed push-blocking hook remains active until its owner changes it.

| Invocation | Behavior |
| --- | --- |
| /bug-hunt | Three hunters and up to three concurrent fixers |
| /bug-hunt 6 2 src/billing | Six hunters and two fixer slots for billing |
| /bug-hunt 4 git-diff --mode=audit | Reproduce changed behavior and save proofs and plan without publishing |
| /bug-hunt --agents=5 --fixers=3 --remote=origin --branch=repairs | Publish each verified repair to origin/repairs |

Fix mode pushes each verified bug, its regression test and the updated root file named bug-progress immediately. Full application validation follows publication. Use a dedicated destination branch when review is required. The coordinator works in a separate checkout and reports cleanup status and published revisions. After successful validation the coordinator deletes bug-progress and pushes a cleanup commit. Incomplete runs retain it for recovery. Completed audits retain proof patches before removing the temporary ledger locally. To replay a proof, apply its patch in a clean checkout of the recorded baseline and run the listed command.

## Final console output

Each run ends with a console-only report covering findings by priority, fixed and outstanding counts, individual causes and changes, verification evidence, baseline and final checks, publication status and cleanup. Audits, empty runs and blocked runs also receive a summary. No report file is created.

## Scheduling

Baseline checks overlap discovery. Independent review starts as proofs arrive. Planning follows completed discovery and review. A dependency queue assigns independent work to reusable, isolated Git worktrees. Each fix runs its own proof and affected checks before immediate publication. The full suite runs at baseline and final validation, with additional runs for uncertain impact, required checks or corrections.
