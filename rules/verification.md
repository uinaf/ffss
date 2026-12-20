---
trigger: always_on
description: Verification, proof, and testing rules
---

## Verification

The repo guide owns proof. Without one, run the cheapest check on the real surface touched that fails if the change is wrong; put lasting checks at the highest affordable layer (real surface, boundary, properties, then units). When event order can break a user guarantee, model-check the interleavings and replay counterexamples on real code.

- For stateful or concurrent behavior, consider Tear. Run `tear skill` for guidance and preserve minimized counterexamples as regression tests.
- Keep gates and hooks enabled; fix change-caused failures without asking.
- When phasing in a new check, baseline existing exceptions individually. Fail on new or worse violations and retire exceptions as they clear.
- When a shared field changes, trace it through each consuming adapter. Verify the observable result or name the platform limitation.
- In async tests, wait for the expected event with a deadline. Advance a controlled clock when elapsed time drives behavior.
- Trace critical journeys across runtime boundaries to durable effects and the next usable action. Check cold starts, existing data and interrupted recovery where they matter. Record which boundaries each check substitutes or bypasses.
- Preserve a redacted reproduction of each production incident before fixing it. Add a regression at the missed boundary. Keep suspected causes separate from observations.
- A check, gate, or model proves a claim only after failing on a negative control (reverted fix, bad input in scratch, removed guard); otherwise report it as an observation.
- Derive expected values from specs, fixtures, real I/O, or properties; mock only at process, network, clock, or randomness boundaries.
- Add regression tests once for uncovered failure modes. On broken tests, fix the code unless the contract changed intentionally or the test pins implementation (then update and say so).
- Performance claims alternate baseline and candidate runs, count work/errors inside the timed region, and report spread and user-visible effect.
- Clean up only processes you started. Report exact commands, revision, failures, and skips; never claim an unexecuted check passed.
