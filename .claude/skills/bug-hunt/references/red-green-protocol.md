# Evidence and handoff

## Hunter

Use the project's native runner. Derive expected behavior from an authoritative contract, invariant or documented caller requirement. Trace a reachable trigger. Exercise real application code with deterministic inputs, clocks, ordering and fixtures. Isolate external side effects. Never mock the failing behavior.

**Test naming rule.** Inspect neighboring tests first. Match the project language, file layout, naming style and test framework. Name each test for the behavior, triggering condition and expected outcome. For example, use `test_checkout_preserves_zero_discount_when_coupon_expires` or `returns an empty page when the offset exceeds the result count`. Use a feature-specific file such as `checkout_test.py` when consistent with the project. Never use tracking IDs, agent names, run numbers or generic labels such as `bug1`, `bug_hunter_1` or `test_regression_2` in project test files, classes, functions, fixtures or display names. IDs belong in external patch metadata, the ledger and commits.

Write one minimal regression test per distinct bug. Run the test alone twice with reset fixtures. Require the exact same assertion mismatch or relevant crash both times. Verify the test was actually selected. A passing test, ambiguous contract, setup error, timeout without proof or flaky result cannot enter the ledger. Record coverage gaps separately.

Use a clean baseline per proof. Stage only the new test and required fixtures in the isolated worktree. Export with `git diff --cached --binary > "$ARTIFACTS/$ID.patch"`. Ensure the patch includes new files and no production edits. Save sanitized run output. Use a fresh baseline worktree for the next proof or restore only your own test changes after verifying the saved patch.

Use BH-<run>-H<number>-<sequence> IDs. Write the following detail lines to a private file, replacing all placeholders. Indent each line by two spaces. Keep the command runnable from the repository root. Never include credentials or private data.

```text
  - Description: <observable defect and impact>
  - Location: <file:line and function>
  - Contract: <source and relevant requirement>
  - Reproduction steps: <1. setup and seed 2. inputs and actions 3. command>
  - Expected behavior: <specific result>
  - Actual behavior: <observed result>
  - Regression test: <repo path and test name> | <ID>.patch
  - RED: <baseline SHA, exact command, two exit codes and matching output>
```

Run `"$PYTHON" "$HELPER" "$LEDGER" add "$ID" "$DETAILS"` immediately. The helper adds one unchecked Markdown item under the run. Confirm the ID appears once. Never directly overwrite the shared file. Report lock timeouts to the coordinator. Only recover a stale lock after confirming no live writer. If agent permissions prevent direct access, send the complete entry to the coordinator for immediate insertion with the same helper.

## Fixer

Apply the assigned test patch to the clean assigned revision with git apply --index. Confirm the original RED reason before production edits. If already green, verify selection and identify the earlier correction. Return a test-only patch for a proven incidental fix after demonstrating RED on the original baseline. Otherwise leave the item open for investigation.

Trace and repair the smallest underlying cause. Check siblings and send independently reproducible additional defects through discovery and planning. Never weaken or skip tests, hardcode test cases, swallow failures or change contracts to make tests pass. Run the identical test unchanged, affected suites, integration checks and relevant static checks. Verify neighboring correct behavior. Stage only owned files explicitly. Export a single combined test-and-fix patch from the index with git diff --cached --binary. Return ID, base SHA, patch path, changed paths, cause, RED and GREEN output and check results immediately. Leave ledger completion, commit and push to the coordinator.
