#!/usr/bin/env python3
"""parity-358: verify per-height cross-client equality from collector.jsonl and summarize."""
import json, sys, collections

EV = "/home/mrstockholmez/parity-358/evidence"
recs = collections.defaultdict(dict)  # h -> node -> record
nodes = set()
for line in open(f"{EV}/collector.jsonl"):
    d = json.loads(line)
    nodes.add(d["node"])
    recs[d["h"]][d["node"]] = {k: v for k, v in d.items() if k != "node"}

nodes = sorted(nodes)
mismatch = []
incomplete = []
fields = ["hash", "prev", "changesHash", "producer", "ts", "nfp", "nwp", "version", "data", "nblocks"]
compared = 0
for h in sorted(recs):
    r = recs[h]
    if len(r) != len(nodes):
        incomplete.append(h)
        continue
    compared += 1
    base = json.dumps({f: r[nodes[0]].get(f) for f in fields}, sort_keys=True)
    for n in nodes[1:]:
        cur = json.dumps({f: r[n].get(f) for f in fields}, sort_keys=True)
        if cur != base:
            mismatch.append({"h": h, "node": n, "a": r[nodes[0]], "b": r[n]})

prods = collections.Counter()
post_spork = [h for h in recs if h >= 31]
for h in post_spork:
    if len(recs[h]) == len(nodes):
        prods[recs[h][nodes[0]]["producer"]] += 1

prices = [(h, recs[h][nodes[0]]["nfp"], recs[h][nodes[0]]["nwp"]) for h in sorted(recs)
          if len(recs[h]) == len(nodes) and 28 <= h <= 36]
blocks_total = sum(recs[h][nodes[0]]["nblocks"] for h in recs if len(recs[h]) == len(nodes))

summary = {
    "nodes": nodes,
    "heights_seen": [min(recs), max(recs)],
    "heights_compared_all4": compared,
    "incomplete_heights": incomplete,
    "mismatches": mismatch,
    "blocks_total": blocks_total,
    "post_spork_h31plus_compared": len([h for h in post_spork if len(recs[h]) == len(nodes)]),
    "post_spork_producers": dict(prods),
    "price_window_h28_36": prices,
}
json.dump(summary, open(f"{EV}/summary.json", "w"), indent=1)
print(json.dumps({k: v for k, v in summary.items() if k != "price_window_h28_36"}, indent=1))
print("price window:", prices)
