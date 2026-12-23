# Exhaustive Adversarial Bug Taxonomy

Every `bug-hunter` must evaluate code in its shard against ALL 12 defect domains. Do not stop after finding surface syntax or null issues.

## 1. Logic, Control Flow & Arithmetic
- Off-by-one errors (`<` vs `<=`, slice bounds, pagination offsets, exclusive/inclusive ranges).
- Operator precedence, short-circuit side effects, bitwise vs logical operators, unintended fallthrough.
- Integer overflow/underflow, floating-point precision loss (money/currency in IEEE-754 floats), division by zero, `NaN`/`Infinity` propagation, negative zero `-0`.
- Broken boolean algebra (De Morgan inversions, unreachable `else if` branches, shadowed variables).
- Sorting/comparison bugs (non-transitive comparators, locale-sensitive string sorting, mutating during iteration).

## 2. Type, Coercion & Serialization Boundaries
- Null/nil/None/undefined/empty-string/empty-array/zero truthiness confusion (`0 || default`, `"" ?? default`).
- Silent type coercion (string `"0"`, `"false"`, `"123abc"` parsed as numbers/booleans).
- JSON/Protobuf/MsgPack/YAML round-trip loss (BigInt/64-bit int truncation, date timezone stripping, `undefined` dropped vs `null`, prototype keys `__proto__`/`constructor`).
- Unicode/encoding hazards (UTF-16 surrogate pairs vs code points, combining marks, case-folding `İ`/`ß`, BOMs, invalid UTF-8 bytes, CRLF vs LF).

## 3. State Machines, Lifecycles & Mutability
- Illegal state transitions, missing terminal states, partial state updates on mid-operation failure (broken atomicity).
- Re-entrancy bugs (calling a function again while an earlier call is in progress or suspended).
- Accidental shared mutable references (default mutable args, shallow copy instead of deep copy, cached object mutated by caller).
- Stale cache / invalidation races, initialization order bugs, double-init or use-after-close/dispose.

## 4. Concurrency, Async & Timing
- TOCTOU (check-then-act races on files, balances, uniqueness checks, locks).
- Unawaited promises/futures, swallowed async rejections, missing `await` in loops/cleanup.
- Deadlocks (inconsistent lock ordering), livelocks, lock held across I/O, event-loop starvation.
- Missing cancellation/timeout propagation, zombie timers/intervals/goroutines/threads.
- Time bugs: wall clock (`Date.now`) used for durations instead of monotonic clock, DST transitions, leap years/Feb 29, timezone offsets, midnight rollovers, epoch/year-2038 limits.

## 5. Error Handling & Fault Tolerance
- Broad `catch` blocks swallowing errors or returning misleading defaults (`null`/`0`/`[]`).
- Partial failure leaving dirty DB rows, orphaned temp files, leaked locks, or half-sent side effects.
- Retries on non-idempotent operations (duplicate charges/emails/writes) or infinite retry storms without backoff/jitter.
- Error messages leaking secrets, stack traces, or losing original cause/context.

## 6. Security & Trust Boundaries
- Injection: SQL, NoSQL, OS command, LDAP, template/SSTI, header/CRLF, log injection, XSS, CSV formula injection.
- AuthN/AuthZ: missing auth middleware on routes, IDOR/BOLA (object ownership not checked), privilege escalation, JWT `none`/alg-confusion/missing expiry/aud check, timing attacks on secret comparison.
- File & Path: path traversal (`../`, symlink escape, zip-slip, null-byte), unrestricted upload types/sizes, insecure temp files.
- Network & Crypto: SSRF (private IP/metadata IP/DNS rebinding/redirects), open redirects, CSRF, weak PRNG for tokens, hardcoded secrets, ECB mode/reused IVs, disabled TLS verification.
- DoS: ReDoS (catastrophic regex backtracking), unbounded decompression/JSON nesting/pagination limits, uncontrolled memory allocation from untrusted input sizes.

## 7. Data Integrity, Databases & Persistence
- Missing DB transactions across multi-step writes; wrong isolation level causing lost updates or phantom reads.
- N+1 query loops, unbounded `SELECT *`, missing pagination stability (cursor drift when rows insert/delete).
- Schema/migration drift: non-nullable column added without default, code reading columns not yet migrated, foreign-key cascade surprises.
- Idempotency key collisions, unique constraint races without `ON CONFLICT`/retry handling.

## 8. Resource Management & Performance
- Unclosed file descriptors, DB connections, HTTP response bodies, streams, event listeners, WebSockets.
- Unbounded in-memory caches/maps/queues growing without eviction or size caps.
- Accidental `O(n^2)` or worse in hot loops (array lookups inside loops, repeated string concatenation/copying, repeated regex compilation).

## 9. Documentation, Spec & Contract Drift (CRITICAL)
- README, docstrings, JSDoc, OpenAPI/Swagger, GraphQL, or CLI `--help` promises behavior the code contradicts (wrong defaults, wrong units, wrong return type, wrong error code, undocumented side effects).
- Comments stating invariants that were violated by later refactors.
- Type annotations / schemas (`zod`, `pydantic`, `TypeScript`, JSON Schema) looser or stricter than runtime checks.
- Examples in docs that fail when executed against the current codebase.

## 10. API, Protocol & Integration Contracts
- HTTP status code misuse (200 on error, 500 on client validation error, missing 404/409/429 handling).
- Backwards-incompatible response shape changes, missing versioning, case-sensitive header assumptions.
- External API assumptions: missing pagination loops, ignored rate limits, unhandled partial responses or non-JSON 502/504 HTML error bodies.

## 11. Configuration, Environment & Build/CI
- Missing or misparsed env vars (`"false"` treated as truthy, empty string overriding default, required secret silently defaulting to dev value in prod).
- OS/path portability (`/` vs `\`, case-sensitive Linux vs case-insensitive macOS filesystems).
- Dependency version conflicts, missing peer deps, stale lockfile, build/bundle tree-shaking stripping side-effect imports.

## 12. Test Suite Blind Spots
- Tests mocking away the exact logic that breaks in production.
- Tautological assertions (`expect(true).toBe(true)`), missing `await` on `expect(...).rejects`, flaky time/order-dependent tests.
