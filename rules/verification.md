## Verification

The repo guide owns proof. Without one, run the cheapest check on the real surface touched that fails if the change is wrong; put lasting checks at the highest affordable layer (real surface, boundary, properties, then units).

- Run focused checks while iterating and the full gate once, when preparing the PR. Keep gates and hooks enabled; fix change-caused failures without asking.
- A check, gate, or model proves a claim only after failing on a negative control (reverted fix, bad input in scratch, removed guard); otherwise report it as an observation.
- Derive expected values from specs, fixtures, real I/O, or properties; mock only at process, network, clock, or randomness boundaries.
- When event order can break a user guarantee, run the real code through generated event orders, for example with [Tear](https://github.com/anomalyco/tear). For a design that no test can run, use a formal model, such as TLA+ checked with [everystate](https://github.com/mattzcarey/everystate).
- In async tests, wait for the expected event with a deadline. Control the clock when elapsed time drives behavior.
- When a shared field changes, trace it through each consumer and verify the visible result.
- Save a redacted reproduction of a production incident before fixing it. Add the regression test at the boundary that missed it. Keep suspected causes separate from observations.
- On broken tests, fix the code unless the contract changed intentionally or the test pins implementation (then update and say so).
- Performance claims alternate baseline and candidate runs and report the spread and the user-visible effect.
- Clean up only processes you started. Report exact commands, revision, failures, and skips; never claim an unexecuted check passed.
