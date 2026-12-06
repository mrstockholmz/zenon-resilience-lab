# Discrimination probes for digitalSloth/go-zenon#4 (head 2801f272, base a8183083)

Each probe file asserts the HEAD behavior and compiles against both trees
(drop into the named package, `go test -run TestPR4Probe -v`):

- `pr4_probe_impl_test.go` -> vm/embedded/implementation: withdrawal input
  range, committed-debit bound, fee-epoch pause scope, pause validation,
  relay proof bound, honest-withdrawal control.
- `pr4_plasma_probe_test.go` -> vm: settlement send with Data > MaxDataLength
  under a valid selector.
- `pr4_probe_escapehatch_test.go` -> vm/embedded/tests: per-domain escape-hatch
  challenges (copied from the head test TestSettlement_InitiateEscapeHatch_Stub).

Result matrix (logs in this directory):

| probe | base a8183083 | head 2801f272 |
|---|---|---|
| withdrawal input index outside batch range | ACCEPTED | rejected (new sentinel) |
| contract withdrawal above committed debit, under cap | ACCEPTED | rejected (cap exceeded) |
| fee epoch under domain-scoped relay pause | BLOCKED | settles |
| global pause with DomainId != 0 | accepted | rejected |
| relay proof > 1060 B | accepted | rejected |
| honest in-range withdrawal (control) | accepted | accepted |
| settlement send Data > 16 KiB, valid selector | priced, accepted | rejected ErrABDataTooBig |
| escape hatch cross-domain clobber | clobbers (no record) | per-domain, both complete |

Suite re-run at the head on a fresh chain-69 devnet: see
../results/run-20261206-025639.log — 9 PASS / 0 FAIL / 2 NOT TESTED, exit 0.
