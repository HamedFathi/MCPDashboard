# Parallel work and immediate publication

## Isolation

Use a fresh external run directory with absolute paths. Create separate detached worktrees with `git worktree add --detach "$DIR" "$BASE"` for the baseline, integration and each active worker slot. Keep baseline and integration separate from the reusable worker pool. Run commands from the assigned directory. Isolate temporary data, databases, ports and caches. Keep the original checkout and index untouched. Run the coordinator's Git publication commands only inside integration. All agents share the one absolute LEDGER path in integration. Ignore worker-local ledger copies.

For dirty scope, capture staged and unstaged changes relative to HEAD and relevant untracked inputs in a private local snapshot. Exclude secrets and generated files. Use the same snapshot for baseline and discovery. Never publish that snapshot. In fix mode rebuild integration on clean HEAD with the reconciled run ledger, and replay proofs there. Block fixes depending on unpublished user changes. Compare against a separately measured clean baseline before publishing. Report both revisions. Never stash, discard or stage the user's edits.

## Distribution

One hunter covers the whole scope. With two, split implementation and cross-module behavior. With three or more, balance N−1 module shards by complexity and reserve one hunter for integration, documentation and configuration. Split further by state, timing or boundary scenarios where needed. Assign every inventory item. If runtime capacity limits concurrency, report the actual width and run remaining shards in waves.

Give each verified defect a single owner and reserve its source and test paths. Serialize overlapping edits and dependencies. Keep a ready queue sorted by priority. Launch concurrent background assignments up to M, one worktree per active optimization based on the latest published revision (initially clean HEAD). On each completion notification process the result immediately, even while other workers run. Refill free slots with independent work. Never hold a publication for a batch boundary.

## Scheduling and worktree reuse

Maintain an in-memory dependency graph. Queue each ID whose prerequisites are published and whose write paths are free. Reserve paths through publication. If the highest priority job is waiting, dispatch the next eligible job. Reevaluate the queue after every completion, conflict or release. A blocked prerequisite blocks only its descendants. Hold conflicting changes for the updated tip. Report unresolved dependency cycles instead of spinning. Keep processing worker notices while the single publisher drains verified results in completion order.

A slot is a run-created detached worktree, never the user's checkout. Reuse free hunter slots for repairs and return idle fixer slots to the pool. Reuse the directory with a fresh assignment and isolated test state. Before reassignment:

1. Wait for the previous worker and child processes to release the slot. Export and verify its complete patch including new files and retain evidence outside the checkout. Preserve failed or uncertain work for recovery.
2. Compare the staged binary diff against the exported patch, verify the expected parent and owned paths, and check for unstaged, untracked or unexpected changes. Only for a byte-identical verified export, restore the explicitly owned staged paths from HEAD in that disposable slot with git restore --source=HEAD --staged --worktree -- followed by the exact paths. Never clean unknown files, use a blanket reset or touch the original index. Quarantine ambiguous slots and allocate a fresh one.
3. Require clean git status including untracked files. Check ignored build outputs, stale processes, fixtures and caches. Reinitialize run-owned mutable state. Reuse only compatible immutable dependency caches. Use `git switch --detach "$BASE"` with the exact next assignment revision. Confirm HEAD, clean status and environment before starting. Use a fresh slot if isolation cannot be verified.

## Affected tests between full runs

Normally run the full suite once for the baseline and once on the final integrated revision. Preserve mandatory repository checks. Repeat final validation after a correction and measure distinct dirty and clean baselines when needed.

- Build an impact map from actual diffs, dependency manifests, reverse imports, test mappings, shared schemas, fixtures, configuration and runtime boundaries. Include transitive consumers. Update it when paths or dependencies change.
- Workers run the current proof, neighboring behavior tests, affected unit and integration suites and relevant static checks. The publisher checks the actual integrated diff again, including changes since the worker base. Always run the current proof on the combined tree. Rerun prior regression tests only when their dependencies or behavioral paths intersect the impact set. Deduplicate identical test selections within a stage. Include shared resource paths, caches, DB access and contention in the impact map. Always measure the assigned workload and its controls against the immediate parent under the measurement protocol. Repeat earlier benchmarks only for interacting workloads until final validation. Give pending publication checks priority for the exclusive measurement slot. Never shorten warm-up or reduce samples for speed.
- If a package boundary is uncertain, widen to its consumers and package suite. For unbounded changes, shared runtime or build configuration, unreliable test selection or unknown impact, run the full relevant suite before publication. Verify tests actually ran. Record why selection widened. Never omit the final full suite or replace it with accumulated targeted results.

## Single publisher

1. Only the coordinator writes the integration index and pushes. Save the reconciled ledger outside integration for recovery. Include the run's ledger and plan in the first fix commit. Later commits change only the relevant record and its implementation and tests. No unrelated files or other failing tests.
2. On each result, check the patch against its allowed paths and the unchanged proof. Apply with `git apply --index "$PATCH"`. Re-run the regression and affected checks on this combined tree. Repeat the measurement protocol against the immediate parent, including guardrails. Apply the affected-test rules above to prior regressions. Record before and after results under the matching entry before checking it. For overlap or new failure, preserve diagnostics, isolate the failed attempt and reassign against the latest tip. Keep other independent completions moving.
3. On success run the following immediately with validated variables. Use a short title, the exact ID and an explicit destination. Inspect staged content before committing. Never use force, skip hooks or stage the whole tree.

```bash
set -e
"$PYTHON" "$HELPER" "$LEDGER" check "$ID"
git add -- performance-progress
git diff --cached --check
git diff --cached
git commit -m "perf: $TITLE [$ID]"
git push "$REMOTE" "HEAD:refs/heads/$BRANCH"
git ls-remote --exit-code "$REMOTE" "refs/heads/$BRANCH"
```

4. Compare the remote SHA with local HEAD or fetch and verify ancestry if the remote advanced. Log the ID, commit and confirmed remote ref externally. A checkbox means verified locally. Only confirmed commits count as published.
5. On commit failure reopen the local checkbox and correct the failure. On an uncertain push, check remote ancestry before retrying. Keep an unpushed commit pending and retry immediately when possible. For divergence fetch, replay only unpublished work onto the updated tip, reconcile ledger entries by ID, and repeat integration tests before pushing. If blocked by permissions or hooks, report the exact blocker and retain each result separately for ordered retry. Never bundle pending fixes into one push. Do not release dependents prematurely.
6. On restart match checkboxes to commit IDs and remote ancestry before assigning tasks. Keep audit proofs, blocked work and the ledger accessible. After mandatory ledger cleanup remove only clean worktrees created by this run after preserving results. Report that the original checkout may trail the remote.
