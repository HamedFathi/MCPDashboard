---
name: performance-hunt
description: Discover measured application bottlenecks in parallel, record failing regression tests, plan repairs and publish each verified fix immediately. Supports discovery-only audits.
argument-hint: "[N=3] [M=N] [scope] [--mode=fix|audit] [--remote=origin] [--branch=name]"
disable-model-invocation: true
---

# Performance Hunt

Act as coordinator. Parse `$ARGUMENTS` as data. The first two positive integers set hunter count N and fixer count M independently. Accept --agents=N and --fixers=M as equivalents. Reject conflicting or invalid options. Scope defaults to the repository, or accepts paths or git-diff. Default fix mode includes immediate pushes. Audit ends after planning.

Read references/scaling-n-agents.md and references/measurement.md beside this file. Pass absolute paths to those references, references/performance-taxonomy.md, references/workloads.md, scripts/compare.py and scripts/progress.py to workers. Use the installed skill directory even in linked worktrees. Set PYTHON to the first of python3, python or py whose `-c "import sys; assert sys.version_info >= (3, 9)"` exits 0, and pass it to workers. Test by running it, since python3 on Windows may be a Microsoft Store stub that is on PATH but fails.

## Output contract

End every run with the console report in section 6, including audits, zero findings, blocked work and early exits. The coordinator prints it once in the final Claude Code response. Never write, export, attach, commit or push a report file. Keep the temporary performance-progress workflow and required test evidence. Record start time, requested counts and baseline revision at entry. Collect worker results as they arrive without delaying publication.

## Before discovery

- Identify repository instructions, Git root, branch, HEAD, working changes, remote and test environment. Use the checked-out branch by default, or its configured upstream destination if present. Explicit --remote and --branch select the publication destination. Verify the destination is intended, permitted and fast-forwardable. On detached HEAD require an explicit destination for publication. Respect permissions, hooks and branch protections. Surface a blocked push path early. Never silently redirect work.
- Use an isolated integration worktree at the starting commit and a unique run ID. Keep run artifacts outside all worktrees. For dirty inputs follow the snapshot rules in scaling-n-agents.md. Record the absolute integration-root path to **performance-progress** as LEDGER. Create it with a Markdown heading if absent. Resume a recognized unfinished run or stop on a conflicting pre-existing file. Never delete unrelated data. Append a run heading with ID, scope and baseline revision, and use unique IDs across runs. Never overwrite unrelated content.
- Freeze the input revision and fixtures, identify test commands and make a quick scope map. For git-diff include the captured changes and affected callers. Let hunters complete detailed inventories of code, contracts, configuration and coverage in their shards.

## 1. Discover and verify

Start one background baseline job in a separate clean checkout of the frozen input. Run the entire repository suite, build, lint, type checks and smoke flows. Capture versions, commands, test identities, failure messages and skips. Launch discovery immediately without waiting for this job. Isolate mutable services, ports and data. Where isolation is impossible, overlap source review and test writing with baseline execution and queue only the conflicting executions. Select budgets, representative workloads and controls up front. Schedule timed measurements separately under references/measurement.md. Never time a benchmark alongside a competing suite, build or agent load on the same host.

Dispatch N performance-hunter agents concurrently in one turn using the partition and isolation rules. Give each the same baseline, its own worktree, shard, ID prefix, artifact directory and shared LEDGER. Require a reproducible benchmark or deterministic resource test, a correctness test and independent confirmation of the measured violation under the measurement protocol. Parallel workers must isolate or serialize resource-sensitive measurements. No production edits or remediation during discovery. Require each worker to return its coverage, proof paths and gaps, including workers with zero findings.

## 2. Report verified performance issues

Each hunter writes its own verified entries immediately through the shared helper using the exact template in measurement.md. No speculative records. As each proof arrives, send the ID, baseline SHA, patch and evidence directly to performance-reviewer for independent review while other hunters continue. Use background review for ready items, without waiting to fill a batch. If no notification channel exists, inspect new ledger entries at worker events and short intervals while discovery runs. Track reviewed IDs and patch hashes in memory. Have the reviewer independently review evidence against budgets, workload fidelity, raw measurements and output equivalence. Replay disputed tests on the baseline. Reuse intact verdicts for identical proofs on the same inputs. Recheck altered or merged evidence.

Before planning, collect baseline results, close every shard and drain all independent reviews. Retry incomplete shards. If coverage or required baseline evidence remains unavailable, report partial results and stop before fixing. Record existing test failures separately from unavailable checks. Resolve duplicate reports into one checkbox per defect, preserving alternate triggers, tests and provenance. Move invalid reports out of the active section into private diagnostics. Only the coordinator may reconcile after all writers exit. Reject generic or ID-based test names. Require project-native names describing the triggering condition and expected behavior before accepting proof. Verify every remaining test patch applies independently and reproduces the recorded failure.

## 3. Plan remediation

Append a plan to performance-progress after discovery closes. Fill one row per verified ID. Map each ID to affected consumers and tests following references/scaling-n-agents.md. Maintain a priority queue of ready IDs and a separate list of blocked prerequisites.

| ID | Priority and impact | Profile evidence and measured cost | Depends on | Owned paths | Fixer | Metric, target, guardrails and acceptance commands |
| --- | --- | --- | --- | --- | --- | --- |

Order by prerequisites first, then measured user impact, frequency, risk and cost. Include test paths in ownership. Resolve cycles by isolating common prerequisites. Document sequencing and any blockers. Keep proofs out of the integrated suite until their individual fixes land. In audit mode keep only the required proof patches and replay evidence, leave production and remote untouched, then proceed directly to cleanup and section 6. With zero findings skip repairs and still validate in fix mode.

## 4. Fix and publish continuously

Launch M parallel performance-optimizer workers when M independent tasks are ready. Keep available slots filled as dependencies clear. Reuse clean worker slots and follow the event loop and affected-test rules in scaling-n-agents.md. Run only the required proof and affected checks per change when impact is known. Each assignment covers one ID. Workers return verified patches immediately. The coordinator integrates, verifies, checks the box, commits and pushes each task immediately upon completion. Never join all workers before publishing. Release dependent work only after confirming its prerequisite on the remote. Preserve every unfinished task and its evidence.

## 5. Validate the integrated application

Repeat all benchmark workloads against the original baseline and final tree under matched conditions. Recheck budgets, target gains, throughput, latency tails, memory, errors and neighboring flows. Require every optimization to retain its benefit and every guardrail to pass. Inconclusive evidence blocks completion. Save sanitized before/after values, units, sample counts, uncertainty, commands, environment and tradeoffs per ID outside the worktrees.

Run the **entire repository test suite** once on the combined final revision in the baseline environment, including every new regression test. Repeat build, lint, type checks, integration and smoke flows. Compare individual outcomes to baseline, including skips, missing tests, failure causes and observable outputs. Have performance-reviewer inspect the cumulative production and test diff. Confirm remote history contains every reported publication.

For any new regression, pause dependent releases, reopen affected entries, reproduce with a test, update dependencies and use the same per-task repair and push loop. Preserve published history. Repeat full validation after the last correction. If blocked, disclose affected commits and outstanding evidence. Never claim success on incomplete validation.

Claim improvement only with measurable resolved failures, all planned fixes published, retained prior passing behavior, no unexplained skips or new failures and completed checks. Zero verified performance issues means no demonstrated improvement.

## Mandatory cleanup before returning the final report

Treat performance-progress as temporary. Wait for all writers to exit. Before deletion reconcile the IDs, evidence, counts and publication results in memory for section 6. Keep these details available through cleanup. On incomplete runs keep the ledger for recovery. Never mark a run complete while cleanup is pending.

- For completed audits, verify the proof patches and in-memory findings, then delete the run-created local performance-progress. For validated zero-finding runs remove the untracked run ledger locally. Neither case needs a push when the remote never received the file.
- For completed repairs require full validation, all run boxes checked and every fix confirmed on the destination. Verify the integration tree is clean and the ledger contains only run-owned content. From integration execute the following in order, stopping on error.

```bash
set -e
git rm -- performance-progress
git commit -m "chore: remove temporary performance-progress after validation"
git push "$REMOTE" "HEAD:refs/heads/$BRANCH"
git fetch "$REMOTE" "refs/heads/$BRANCH"
git merge-base --is-ancestor HEAD FETCH_HEAD
test -z "$(git ls-tree --name-only FETCH_HEAD -- performance-progress)"
test ! -e "$LEDGER"
```

Confirm the cleanup commit changes only performance-progress. If the remote advanced, verify the final revision again and never delete another run's ledger. On failure retain the recovery copy and report cleanup pending. After success remove all run-created ledger copies, including those in temporary worktrees and recovery storage. Preserve test files and Git history. Report cleanup status and the deletion commit SHA when applicable.

## 6. Final console report

Print **Performance Hunt — final results** directly in the console after cleanup, or immediately before an early stop. Use the user's language. Fill all sections from evidence. Use compact tables and short per-ID details. Include every verified ID, even on large runs. Never substitute a file location or a sample of findings for the report. Redact secrets and personal data.

### Outcome and counts

Start with the run outcome (complete, audit, partial or blocked), verified total, optimized total, outstanding total and the most important observed effect. Include elapsed time, baseline and discovery durations (overlapping times are not additive), review and fixing durations, full-suite run count, reasons for broader retests, worktrees reused, scope, mode, branch, starting and tested revisions, requested vs actual peak hunter and fixer counts, inspected files and coverage gaps.

| Priority | Verified | Optimized | Open | Blocked | Total outstanding |
| --- | ---: | ---: | ---: | ---: | ---: |

Print rows for Critical, High, Medium, Low, any unassigned priority and a total. Use the project's equivalent scale if applicable. Give a breakdown by component or category. Count each verified root cause once under its primary category. Reconcile against the deduplicated ledger, test results and Git history before responding.

- Verified = Optimized + Open + Blocked. Outstanding = Open + Blocked. Assign one current state per ID. Count a resolution only if its unchanged proof passes on the latest tested integrated tree and the required checks for that change passed. Reopened items are outstanding. Separate publication status from resolution.
- Count rejected, duplicate and inconclusive candidates separately and summarize why they were excluded. Never count them as confirmed issues. Give the resolution rate as Optimized divided by Verified, or N/A for zero verified.
- Audits have zero fixes and zero pushes. Keep verified issues open or blocked and include the proposed priority, dependencies, proof patch and replay command. For incomplete discovery label counts as confirmed so far. Distinguish a measured zero from unknown, unavailable and not run.

### Findings and changes

| ID | Priority | Component and location | Observed impact | Root cause | Action and result | State | Commit and push |
| --- | --- | --- | --- | --- | --- | --- | --- |

Give every ID a row. Explain the specific implementation change and files touched, or why it remains unresolved, its dependency and remaining action. Distinguish attempted, reverted and retained changes. Describe incidental fixes using the responsible commit. Include the supporting evidence below each row or in a keyed list.

For every workload include metric and unit, direction, budget and source, environment, input size, concurrency, sample count and benchmark command. Show baseline → integrated result, absolute change, percentage gain, uncertainty or deterministic repetitions, target verdict and guardrail results. Distinguish parent-to-patch gains from end-to-end gains. For paired data use the measured median paired gain and interval. For deterministic counts use the baseline as denominator, reversing the sign for lower-is-better metrics. If baseline is zero, show only the absolute change. Never combine unrelated percentages. Include the number of benchmarks added and workloads improved, unchanged, regressed, inconclusive or unmeasured. Name any resource or correctness tradeoffs.

### Validation and publication

| Check or suite | Baseline | Final | Change | Verdict |
| --- | --- | --- | --- | --- |

Include exact commands, total tests and passed, failed, skipped and errored counts before and after. Separate new tests from recovered tests. List new regressions, resolved regressions, remaining pre-existing failures, missing checks, build, lint, type checks, integration and smoke results. Include independent review findings. Never infer success from a skipped or unavailable check.

Close with counts of distinct files changed, tests added, repair commits, remote-confirmed commits and pending pushes. List relevant SHAs and destination branch. Count cleanup commits separately. State whether performance-progress was removed locally and remotely, retained for recovery or never created. Include any cleanup error, residual risks and the final evidence-based verdict. If totals disagree, disclose the discrepancy and mark the run partial.
