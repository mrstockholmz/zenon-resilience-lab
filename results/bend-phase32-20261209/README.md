# Phase 3.2 (go-zenon#358): full Bend conformance + fault injection on both 0.0.11 heads

Run 2026-12-09 on nummer13 (i7-4770), go-zenon-bend:2.0.40 / -verdict images, native bend 2.0.40 (~/.local/bin/bend) for the v1 steps 1+3.

## go-zenon @ f8486f6719649806a6ba341c9bd52a91d61fbe4a (PR #359 head)
Command: `test/bend/run.sh` (all six steps, default DEPTH=2). Exit 0, `PASS`.
- proofs: ledger + escrow ALL PROOFS CHECK (proofs.log)
- verdict: both ALL PROOFS CHECK, Lean-proven kernel (verdict.log)
- mutants: 33/33 caught (mutants.log, mutants-detail.log)
- node: 8/8 `-tags bendrules` tests PASS (node.log)
- node faults: 13/13 `-overlay` faults caught (node-faults.log, node-faults-detail.log)
- exhaustive DEPTH=2: 960 sequences compared, 0 different (exhaustive.log)

## go-zenon-v1 @ a730351f026746f331d88ae6c9b46b5d93d4e6f1 (PR #168 head)
Command: `test/bend/run.sh` (steps 0-5; run.log), then `VERDICT=0 MUTANTS=0 NODE=0 FAULTS=0 DEPTH=2 SHARDS=4 test/bend/run.sh` (step 6; run-step6.log). Both exit 0.
- pin: bend 2.0.40 native + verdict image
- proofs: 11/11 suites ALL PROOFS CHECK
- verdict: 11/11
- mutants: 195/195 caught
- node: 11/11 differential traces PASS (BEND_RANDOM=40)
- node faults: 48/48 caught
- exhaustive DEPTH=2 SHARDS=4: 914 sequences compared, 0 different

Posted: go-zenon#359 …#issuecomment-7537721627, go-zenon-v1#168 …#issuecomment-7537741314.
The bulky per-fault go test outputs (go-zenon node-faults-output/, 9.2 MB) are kept on the runner, not committed.
