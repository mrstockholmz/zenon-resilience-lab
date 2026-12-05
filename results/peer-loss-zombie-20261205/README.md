# Zombie networking after simultaneous total peer loss (2026-12-05)

Found during the M-4 frontier-agreement watch (0x3639/go-zenon#17). Two
long-running mainnet follower nodes lost **all** p2p connections in the same
second and then never reconnected — 57 h of total network silence, no error
logs, RPC/consensus healthy. Restart recovered both instantly.

## Nodes

| node | binary | datadir | RPC | role |
|---|---|---|---|---|
| l6-m2 | dev @ 54f6bad (self-built) | ~/l6-sync | 36997 | M-4 dev-under-test |
| m5 | official v0.0.10 release | ~/m5-baseline | 38997 | M-4 reference |
| mainnet znnd | v0.0.10 (Conductor) | /var/lib/znnd/.znn | 35997 | unaffected control |

Both affected nodes use the **legacy (RLPx) p2p backend** with default
seeders (the libp2p activation spork is not active on mainnet; 128-hex
peer IDs in the logs are legacy node IDs, not libp2p).

## Timeline (UTC)

- 2026-11-29 11:57 — M-4 watch starts; both nodes at mainnet tip, following
  normally (~10 s momenta, 520 live agreement samples over 3.6 days).
- **2026-12-03 02:34:40** — both nodes insert the same last momentum
  (h 14,770,242, hash e5156f21…776e). Mainnet continued (tip was ~14,783,8xx
  at restart).
- **2026-12-03 02:35:10–18** — every peer connection of BOTH nodes
  (~16 each, mostly the default seeders) logs `message handling failed
  reason=EOF` within 8 s (l6: 16 EOFs 02:35:10–17; m5: 15 EOFs 02:35:10–18,
  9+ identical peer IDs in both bursts). The mainnet node on the same box
  logs **zero** drops in the same window and shows only normal churn
  before/after.
- 2026-12-03 02:38 → 2026-12-05 11:49 — both nodes peerless and frozen.
  `stats.syncInfo` = state 3, currentHeight 14,770,242, targetHeight 0.
  M-4 watch keeps logging `agree: true` — vacuously (both frozen at the
  same frontier).
- **2026-12-05 11:49 / 11:52** — manual restart of m5, then l6. Both
  immediately dialed out, synced ~13.5 k blocks to tip, state 1→2.

## Evidence that the nodes were network-dead (not just peerless)

- `ss` by PID: l6 held 4 sockets (UDP+TCP listen, RPC×2), m5 held 7 — zero
  peer connections, zero SYN-SENT, for the whole frozen era.
- AF_PACKET capture, 70 s, both discovery ports (validated with a control
  packet): **0 UDP packets in/out, 0 outbound TCP SYN to any :35995**
  (`sniff-70s.txt`). The legacy dialer was not even attempting.
- Seeders were alive and reachable the whole time: `connect()` to
  135.148.149.29 / 5.9.153.75 / 167.99.47.146 :35995 all OK from the same
  box, and the unaffected mainnet node held **live sessions to 5 of the
  exact seeder IDs** that had EOF'd the frozen nodes.
- pprof goroutine dumps of m5 (`m5-goroutines.txt`, `-2.txt`, 45 s apart):
  - `p2p.(*Server).run` select loop alive (server.go:464).
  - `discover.(*udp).loop` and `readLoop` alive.
  - `p2p.(*discoverTask).Do` present, in `time.Sleep` at dial.go:230 —
    goroutine ID advanced 13406217 → 13406243 in 45 s, i.e. the discovery
    task **cycles every ~5–7 s but each cycle emits no packet and no dial**.
  - Zero findnode/bondall/pingpong goroutines in either dump.
- No inbound connections arrived either (listen ports 36995/38995 had 0
  established connections throughout).

## What is NOT explained

1. The trigger: why did ~31 connections across two processes (and only
   those two) receive clean remote FINs within the same 8 s, while a third
   node on the same host kept all of its? No local network event in
   syslog/journal at 02:35; mainnet node's connections (incl. to the same
   seeders) survived.
2. The exact line-level reason the discovery/dial pipeline goes sterile.
   Static reading says a discoverTask cycle should either findnode (UDP)
   or dial (TCP) once the table has candidates; the observed behaviour
   (cycles complete, nothing emitted, all failures Debug-gated so invisible
   at info level) points at the candidate/bond-cache path
   (`Table.refresh` → `bondall` skipping pingpong for DB-cached nodes with
   findFails==0) but this is **not proven**. Frozen node DBs preserved
   (`m5-network-db-frozen/`, `l6-network-db-frozen/`) for follow-up.

## Files

- `stuck-state.txt` — RPC + ss capture of the frozen state
- `m5-eof-burst.txt` — m5's EOF log lines (02:35:10–18)
- `m5-goroutines.txt`, `m5-goroutines-2.txt` — frozen-state dumps (45 s apart)
- `m5-goroutines-healthy.txt` — post-restart control (syncing, 16 peers)
- `sniff-70s.txt` — packet-capture result (0 packets; control validated)
- `m5-network-db-frozen/`, `l6-network-db-frozen/` — discovery node DBs at the frozen state
- watch log: ~/l6-results/m4-frontier-watch.log (864 samples; live era
  521 samples 2026-11-29 11:57:32Z→2026-12-03 02:38:10Z h14,749,540→14,770,242,
  1 disagreement = transient ref-RPC null 2026-12-01T13:07:45Z;
  frozen era 343 samples, all trivially equal at h14,770,242)
