# Tests

Clean the diff's tests; the whole suite only when asked. A good test fails
when a contract breaks and survives refactors
([Change-Detector Tests Considered Harmful](https://testing.googleblog.com/2015/01/testing-on-toilet-change-detector-tests.html)).

- **Contract look-alikes stay,** even when exact, static, or slow: strings,
  snapshots, interaction checks, and source checks that guard a public API,
  protocol, config, migration, storage, security, platform, release, legal
  copy, or audit event. So does the only proof of an auth expiry, rotation,
  or lease timeout that injects a clock. Assert the fields that matter.
- **Source-shape policy** goes in a linter, type, or build check.
- **Mocks** sit at process, network, clock, or randomness boundaries.
- **Expected values** come from a spec, fixture, captured real I/O, or a
  property. Values copied from the subject's output, or snapshots accepted on
  first run, assert nothing.
- **Unknown values** (a generated ID, a token) match by shape, such as a UUID
  pattern. `expect.any(String)` and `toBeDefined()` also pass an empty
  string or the wrong field.
- **Waits** assert on the thing waited for. Fixed sleeps, `waitForTimeout`,
  and `networkidle` go. A retry that hides a flaky test is a race to report.
- **Skips** keep an owned reason, or get reported.
- **Negative cases** fail for the reason they name.
- **Tombstones:** delete a test that only asserts a removed feature stays
  gone.
- **A test that breaks after a code change:** fix the code, unless the
  contract changed on purpose or the test pins implementation; then update
  it and say so.
- **New tests** name the contract and the regression that turns them red. One
  per contract, at the highest layer the gate can afford: real surface, owned
  boundary, property, then unit for pure logic. A regression test fails on the
  pre-fix code.

## Pruning a suite

1. **Target.** Name the owners in scope and a cost goal (suite CPU time,
   test lines). Report the coverage change.
2. **Baseline** at a pinned revision: counts, test and support lines,
   coverage from the repo's command, per-file results, and suite CPU time
   (`user` plus `sys`; elapsed time hides work on many cores). Report failing
   tests as defect candidates and keep them as they are, still failing. Only a
   test whose contract changed on purpose is updated, with the change named.
3. **Read by owner.** Split along production owners; read each test with its
   owner.
4. **Mark each test:** R (retain: the contract and the bug it catches), F (fix
   a vacuous assertion), C (consolidate: name the absorbing keeper), D (delete:
   name the remaining proof, or why no contract exists). Missing evidence, keep
   it. Then cut redundant layers: one contract replayed through mocks around a
   stronger boundary suite, and a slow surface test that walks every branch
   of a pure decision: keep one case there, move the rest to unit tests.
   After consolidating, run the kept files shuffled and one at a time where
   the runner allows, to catch order dependence.
5. **Remove dead seams:** test-only exports, flags, and support files a removed
   test kept alive; run the repo's dead-code check. Report published symbols
   instead.
6. **Prove keepers:** in a scratch copy, break the owner once per moved
   contract and confirm the keeper fails. Offer a second model's review of the
   deleted tests; send code to another provider only on the user's yes. A human
   reviews every cut that touches auth, permissions, or credentials before
   merge.

Report baseline and final counts, lines (production and test apart),
coverage, and CPU time; what was removed; look-alikes kept and why; seams
removed; mutations caught; defects found; steps skipped and why.
