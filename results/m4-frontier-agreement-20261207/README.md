# M-4: 8-day frontier agreement watch — dev 54f6bad vs v0.0.10

1,151 samples, 2026-11-29T11:57Z -> 2026-12-07T11:38Z, one frontier poll per 10 min.
Nodes: go-zenon dev @ 54f6bad (legacy backend, port 36997) vs official v0.0.10
binary (port 38997). Three eras: live 520 (519 agree, 1 transient ref-RPC null),
frozen 344 (vacuous — both zombie-frozen at h14,770,242 after the 2026-12-03
02:35Z total peer loss, see go-zenon#360), post-restart 287 (286 agree, 1
one-block skew healed next sample). 0 same-height hash mismatches in the log.

Files: m4-frontier-watch.log (raw JSONL), README.txt (era segmentation output).
Context: 0x3639/go-zenon#17 (M-series). Collection 2026-12-07.
