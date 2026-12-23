# Workload selection

Read existing benchmark definitions, application contracts, fixtures and available sanitized workload summaries. Select realistic data volumes and distributions. Label synthetic fixtures and limit conclusions to measured conditions. Use disposable local or authorized test environments with bounded resource use. Never load-test live systems.

For each operation record the user-visible result, primary metric, guardrails and relevant combinations.

- Compare a small control, typical case and representative high volume. Use multiple sizes to distinguish fixed setup from per-item cost.
- Include skew, duplicates, empty results and high cardinality when relevant. Compare cold start, warmed steady state and cache invalidation separately.
- Cover single-worker and realistic concurrent loads. Hold offered load constant for latency comparisons. Report completed work, rejected requests and timeouts together.
- Include a neighboring operation likely to pay for the optimization, such as writes after adding an index. Check sustained behavior for retention and queue buildup.
- Use the same input sequence, output assertions and completion boundary on both revisions. Capture resource costs alongside elapsed time. Record skipped combinations and limitations.

Example: for an order page, seed customers with both shared and distinct identities. Compare one order and a full page. Count queries during complete page materialization, verify the same customer data and ordering, then measure response time and allocated bytes. Use the project's query budget and actual results to determine eligibility.
