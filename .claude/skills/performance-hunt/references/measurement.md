# Measurement and acceptance

## Establish the decision rule

Before sampling, record the workload, metric and units, preferred direction, sample count, minimum meaningful gain, allowed tradeoffs and pass criteria. Use project budgets, documented service objectives, a comparable known-good revision or a justified deterministic bound on work. Cite the source. Never invent a service objective or choose thresholds after seeing results. Without a defensible expectation, report an observation outside the ledger. A hot function alone proves nothing.

Use a project-native benchmark with a behavioral correctness test. Prefer a deterministic regression test when possible, such as a query count independent of page size. Keep variable timing checks in the benchmark suite. Avoid brittle stopwatch assertions in ordinary unit tests. Follow local naming conventions. Examples include `test_order_list_fetches_customers_in_one_batch` and `BenchmarkInvoiceExportLargeLedger`. Never use IDs, agent names or generic sequence numbers in project test names, fixtures or files.

## Control the experiment

- Use equivalent optimized builds, runtime flags, hardware, power mode, dataset, seed, concurrency, cache policy, service versions and reset steps. Separate cold and steady-state runs. Define warm-up and exclusions in advance. Keep raw samples, including failures and outliers. Do not mix profiler overhead into timing comparisons.
- Analyze, write tests and optimize in parallel. For timing and resource measurements reserve independent machines or use one exclusive host slot. On shared hardware pause competing builds, tests and other heavy tasks during measurement. Separate worktrees alone do not isolate CPU, memory, disk or database load. Invalidate contaminated runs with reasons.
- Check output values, ordering, side effects, durability, freshness, accuracy and error rates. Count completed useful work. Reject apparent gains from dropping work, deferring it past the measured window, reducing input, hiding errors or weakening correctness. Include background completion and cleanup where applicable.
- For deterministic counts, reproduce the same violation twice from fresh state, then require the unchanged bound to pass twice after repair. For variable metrics follow the project's statistical protocol or use the paired method below. Independently confirm discovery on a fresh dataset of measurements before recording it. Establish causality with profiles, traces, query logs or counters.

## Paired fallback for positive measurements

Use at least 12 independent matched pairs per experiment. Preselect the count. Balance randomized AB and BA order and reset between trials. Each pair is a separate trial, never adjacent requests from one run. For tail latency compute the percentile from enough requests per trial to estimate it reliably. Record request counts. If independence, precision or stability is inadequate, mark inconclusive. Use a project-appropriate method for zeros, correlated samples or multiple simultaneous claims.

Write CSV with header `before,after`, one pair per row in the same units. For discovery against a known-good reference, put reference first and current second. For absolute positive budgets use the fixed budget in the first column and independent observed values in the second. For optimization put current parent first and patched revision second. For final validation use the original baseline first and integrated revision second.

```bash
"$PYTHON" "$COMPARE" latency.csv --direction lower --floor 5
"$PYTHON" "$COMPARE" throughput.csv --direction higher --floor -2
```

These illustrative thresholds require at least 5% latency reduction and allow up to 2% throughput loss. Replace with justified project criteria. Positive gain is better. The helper reports marginal medians and a conservative two-sided 95% order-statistic interval for median paired percentage gain. For discovery require a definite fail against the allowable floor, e.g. zero for an absolute budget. For remediation require a pass against a positive gain floor and separately recheck the original budget and all guardrails. Exit 0 means pass, 1 means fail or inconclusive (inspect JSON), 2 means invalid input. Never treat inconclusive as proof. Do not repeatedly resample until a desired verdict appears.

## Shared evidence

Use PH-<run>-H<number>-<sequence>. Stage only a single issue's tests, fixture and benchmark in its isolated checkout. Export `git diff --cached --binary > "$ARTIFACTS/$ID.patch"` and verify it independently against the untouched baseline. Keep raw data and traces outside Git. Sanitize all evidence. Fill every line below in a private details file with two leading spaces.

```text
  - Description: <measured cost and affected operation>
  - Location: <path, symbol and causal profile evidence>
  - Contract: <budget, reference revision or justified bound and source>
  - Reproduction steps: <setup, fixture, seed, warm-up, concurrency and commands>
  - Expected behavior: <target, unit and required functional result>
  - Actual behavior: <observed value, unit, distribution and impact>
  - Regression test: <project path, meaningful test name and command>
  - Benchmark: <path, workload, command and proof patch>
  - Environment: <revision, build, machine, runtime, cache state>
  - Baseline evidence: <replications, sample counts, uncertainty and artifact paths>
  - Guardrails: <correctness checks, secondary metrics and tolerances>
```

Run `"$PYTHON" "$HELPER" "$LEDGER" add "$ID" "$DETAILS"` immediately. Confirm one unchecked entry. Never overwrite another writer. On access failure submit the complete record to the coordinator for immediate insertion. Report lock timeouts and verify there is no live writer before recovering stale locks. Only the coordinator uses check or reopen.
