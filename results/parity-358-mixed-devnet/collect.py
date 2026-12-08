#!/usr/bin/env python3
"""parity-358 evidence collector: poll 4 nodes (2x go-zenon #359, 2x go-zenon-v1 #168),
record every momentum seen per node, and diff cross-client per height."""
import json, time, urllib.request, sys, os

NODES = {"gz1": 47201, "v1a": 47202, "gz3": 47203, "v1obs": 47204}
OUT = "/home/mrstockholmez/parity-358/evidence"
os.makedirs(OUT, exist_ok=True)
SEEN = {}   # height -> {node: record}
MISMATCH = []

def rpc(port, method, params):
    req = urllib.request.Request(
        f"http://127.0.0.1:{port}", method="POST",
        data=json.dumps({"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).encode(),
        headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=8) as r:
        return json.load(r).get("result")

def slim(m, nblocks):
    return {"hash": m["hash"], "prev": m["previousHash"], "changesHash": m["changesHash"],
            "producer": m.get("producer"), "ts": m["timestamp"],
            "nfp": m.get("nextFusionPrice"), "nwp": m.get("nextWorkPrice"),
            "version": m.get("version"), "data": m.get("data"), "nblocks": nblocks}

def check_height(h):
    recs = SEEN.get(h, {})
    if len(recs) < 2:
        return
    vals = {n: json.dumps(r, sort_keys=True) for n, r in recs.items()}
    if len(set(vals.values())) > 1:
        MISMATCH.append({"height": h, "records": recs})
        with open(f"{OUT}/MISMATCH.json", "w") as f:
            json.dump(MISMATCH, f, indent=1)
        print(f"!!! MISMATCH at h{h}: {list(recs)}", flush=True)

def main():
    t0 = time.time()
    log = open(f"{OUT}/collector.jsonl", "a")
    last_h = 0
    while True:
        for name, port in NODES.items():
            try:
                fm = rpc(port, "ledger.getFrontierMomentum", [])
                tip = fm["height"]
            except Exception as e:
                print(f"{name}: frontier error {e}", flush=True)
                continue
            lo = max(1, last_h - 2)  # small overlap, re-orgs visible
            if tip < lo:
                continue
            try:
                det = rpc(port, "ledger.getDetailedMomentumsByHeight", [lo, tip - lo + 1])
            except Exception as e:
                print(f"{name}: detail error {e}", flush=True)
                continue
            for entry in det.get("list", []):
                m = entry["momentum"]
                h = m["height"]
                rec = slim(m, len(entry.get("blocks", [])))
                SEEN.setdefault(h, {})[name] = rec
                log.write(json.dumps({"node": name, "h": h, **rec}) + "\n")
                check_height(h)
            log.flush()
        done = [h for h, r in SEEN.items() if len(r) == len(NODES)]
        if done:
            last_h = max(max(done), last_h)
        tips = {}
        for name, port in NODES.items():
            try:
                tips[name] = rpc(port, "ledger.getFrontierMomentum", [])["height"]
            except Exception:
                tips[name] = -1
        print(f"[{int(time.time()-t0)}s] tips={tips} complete={len(done)} mismatches={len(MISMATCH)}", flush=True)
        time.sleep(5)

if __name__ == "__main__":
    main()
