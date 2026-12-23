# Where to measure

Use these as investigation prompts. Require a reproducible impact and a causal trace for each finding.

| Area | Inspect | Evidence and counterchecks |
| --- | --- | --- |
| CPU and algorithms | repeated scans, parsing, sorting, serialization | CPU samples, work counts and scaling curve across sizes |
| Allocation and retention | copies, unbounded collections, event subscriptions | allocated bytes per operation, live heap after repeated cycles, GC pauses and peak RSS |
| Persistence | per-row queries, redundant materialization, excess reads | statement counts, query plan, rows scanned, connection wait, write cost |
| Remote and file I/O | redundant calls, chatty protocols, buffering | bytes, round trips, time to completion, backpressure and retry rates |
| Async and concurrency | contention, queue growth, blocked workers | wait profiles, queue depth, tail latency, throughput, starvation and cancellation |
| Caching | repeated misses, invalidation, stampedes | cold and warm cost, hit rate, memory cap, freshness and isolation |
| UI and rendering | unnecessary renders, layout, oversized assets | frame times, interaction latency, transfer size and visual equivalence |
| Startup and builds | eager initialization, dependency loading, invalidation | time to readiness, first real operation, clean and incremental build cost |
| Batch and streaming | repeated enumeration, excessive batching, eager reads | completed records per second, first result, memory, final flush and ordering |
