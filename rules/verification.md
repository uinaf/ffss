---
trigger: always_on
description: Verification, proof, and testing rules
---

## Verification

The repo guide owns proof. Without one, run the cheapest check on the real surface touched that fails if the change is wrong; put lasting checks at the highest affordable layer (real surface, boundary, properties, then units). Model-check races, retries, and state machines, and replay counterexamples on real code.

- Keep gates and hooks enabled; fix change-caused failures without asking.
- On Vitest `>=5.1`, iterate with `--since-last-run` (`vp test run --since-last-run` or `vitest run --since-last-run`), then finish with the full suite (`--since-last-run` tracks imported modules only, not `fs` reads, templates, or spawned binaries).
- A check, gate, or model proves a claim only after failing on a negative control (reverted fix, bad input in scratch, removed guard); otherwise report it as an observation.
- Derive expected values from specs, fixtures, real I/O, or properties; mock only at process, network, clock, or randomness boundaries.
- Add regression tests once for uncovered failure modes. On broken tests, fix the code unless the contract changed intentionally or the test pins implementation (then update and say so).
- Performance claims alternate baseline and candidate runs, count work/errors inside the timed region, and report spread and user-visible effect.
- Clean up only processes you started. Report exact commands, revision, failures, and skips; never claim an unexecuted check passed.
