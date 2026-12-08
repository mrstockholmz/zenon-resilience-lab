# parity-358 — mixed-client devnet across the DynamicPlasmaSpork boundary

Evidence for zenon-network/go-zenon#358 Phase 3.3: a mixed
**go-zenon (0.0.11, PR #359)** + **go-zenon-v1 (PR #168)** devnet crossing the
DynamicPlasmaSpork enforcement height under transaction load, with per-height
comparison of every momentum on every node.

## Setup

- 4 nodes on 127.0.0.1, legacy RLPx backend, chain 69, genesis =
  go-zenon `docker/devnet/genesis.json` **verbatim**
  (sha256 48d4d863…, dynamic-plasma spork `0000…0002` activated,
  enforcementHeight 30).
- `gz1` (pillar dev1) + `gz3` (pillar dev3): go-zenon dev+#359 @ f8486f671964,
  go1.27.4, sha256 f76d97ac…
- `v1a` (pillar dev2) + `v1obs` (observer): go-zenon-v1 dev+#168 @
  a730351f0267, go1.26.0, sha256 47548c44…
- Full provenance: provenance.txt. Collector: collect.py (polls all four
  RPCs every 5 s, records every momentum per node, diffs per height).
- Load: labctl (zenon-resilience-lab) probe/contend/fuse runs, entering via
  go-zenon RPCs (47201/47203) and the v1 RPC (47202): 26 PoW sends (probe1,
  26/26 included), one 5,000 QSR fuse, a 3-account contention burst
  (3 fund + 3 fuse + 10 burst txs), 30 fused-plasma sends submitted via the
  v1 RPC (probe2, 30/30 included, 0 PoW needed). All included, 0 rejected.

## Results (see summary.json for machine-readable form)

- Genesis parity: both clients compute the identical genesis momentum hash
  `34eb0f5140572fb84ff0b21959a9bfbd80730557d4d90d659f6cf78aad5af72d` (h=1);
  v1 `genesishash` on the go-zenon file agrees.
- Spork crossing: `nextFusionPrice`/`nextWorkPrice` = 0 through h30, 1000/1000
  from h31 on, identical on all four nodes at every height.
- Chain parity: **164 heights (h1–h164) with all four nodes reporting** show
  identical momentum hash, previousHash, changesHash, producer, timestamp,
  price fields and block count. **Zero mismatches, zero incomplete heights**
  (MISMATCH.json was never created). 118 account blocks cemented.
- Both validation directions: 134 post-spork heights, producer rotation
  dev1(go-zenon) 45 / dev2(v1) 45 / dev3(go-zenon) 44 — v1-produced
  momentums are validated/cemented by the go-zenon nodes and vice versa
  (per-height producer fields identical on all four nodes).
- Embedded-state parity: after a 5,000 QSR fuse,
  `embedded.plasma.get` returns currentPlasma = maxPlasma = 10,500,000,
  qsrAmount = 500,000,000,000 on both clients; `embedded.token.getAll`
  set-equal; `embedded.spork.getAllActiveSporks` byte-identical.
- No ERROR/panic lines in any node log.

## One explained non-divergence

`embedded.pillar.getAll` `currentStats.producedMomentums` transiently differs
between the clients at the same frontier (observed: gz 42/38/36 vs v1
44/39/37 at h121; ground truth from the verified chain = 44/39/37). Root
cause: go-zenon serves these counters from a background **consensus cache
refreshed every 5 minutes** (`rpc/api/embedded/consensus_cache.go`,
`time.Minute * 5`), while v1 computes them at the frontier. Cosmetic,
self-healing, consensus-irrelevant — noted so operators/explorers are not
surprised by transient cross-client differences in this one view.

## Files

- collector.jsonl — every momentum record from every node (node, h, hash,
  prev, changesHash, producer, ts, nfp, nwp, version, data, nblocks)
- summary.json — aggregate verification (summarize.py output)
- provenance.txt — binary/source/toolchain pins
- MISMATCH.json — absent by design (created only on a divergence)
- logs: gz1.out, gz3.out, v1a.out, v1obs.out (node logs), probe1.out,
  contend1.out, probe2.out (load runs)
