# Combinatorial & Function-Exhaustive Analysis Protocol

Single-input happy-path review misses interaction bugs. For every non-trivial function, handler, or state machine in your shard, construct an adversarial input & state matrix.

## 1. Per-Function Input Equivalence & Boundary Classes
For every parameter, derive its equivalence partitions and extreme boundaries:
- **Numbers:** `0`, `-0`, `1`, `-1`, `min`, `max`, `min - 1`, `max + 1`, fractional/precision edge (`0.1 + 0.2`), `NaN`, `Infinity`, `-Infinity`.
- **Strings:** `""`, `" "` (whitespace only), single char, max length + 1, Unicode/emoji/RTL/combining chars, embedded `\0`/`\n`/`\r`, injection payloads (`' OR 1=1--`, `../`, `<script>`), numeric strings (`"0"`, `"1e5"`).
- **Collections:** `[]`/`{}`, length `1`, duplicates, unsorted, already sorted, reverse sorted, sparse/holes, huge size (DoS), nested/cyclic references.
- **Nullables / Optionals:** omitted/undefined, explicit `null`, wrong runtime type (at untrusted boundaries).
- **Dates / Time:** epoch `0`, pre-1970, DST spring-forward/fall-back hour, `Feb 29`, `23:59:59.999Z`, non-UTC offset, far future.

## 2. Pairwise (2-Way) Combination Coverage
When a function has `K` inputs/flags/states (e.g., `role × authState × resourceOwner × featureFlag × payloadState`), full Cartesian products explode, while most real-world interaction bugs are triggered by **2-way or 3-way combinations**:
- Test every pair of **(parameter boundary × parameter boundary)** that interacts in branches or predicates.
- Test every pair of **(initial system state × action)** (e.g., `empty / active / paused / deleted / expired` × `create / read / update / delete / retry`).
- Test every pair of **(config/feature flag × code path)** (e.g., `cache=on/off × strictMode=on/off × debug=on/off`).

## 3. Control-Flow & Path Interaction Checklist
For every function:
- Trace **both** branches of every `if`, ternary, `??`, `||`, `&&`, `switch`, and loop (`0`, `1`, and `>1` iterations).
- Trace **every exception/error return** at every fallible call site (I/O, parsing, DB, network, child process): what state was already mutated before the throw?
- Trace **concurrent / repeated invocation**: what happens if `fn(x)` is called twice simultaneously with the same `x`, or called again immediately after a failure?

## 4. Contract Triangulation (Code vs. Docs vs. Callers)
For every exported function or endpoint, compare ALL FOUR sources:
1. **Implementation** (what it actually does)
2. **Type / Schema Signature** (what it claims to accept and return)
3. **Documentation / Comments / Specs** (what it promises to humans and clients)
4. **Actual Callers** (what arguments callers pass and what return/error shapes they assume)

Treat contradictions as prompts for a test. Only a reproducible contract failure qualifies for bug-progress.
