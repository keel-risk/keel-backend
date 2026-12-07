#!/usr/bin/env python3
"""Compare the factory's deploy events in Hubble with the 12 pools of the 4 November census.

Run from the repository root after saving the BigQuery result of hubble-factory-events.sql:

    python3 docs/evidences/2026-12-07-blend-pool-coverage/compare_hubble.py

Reads raw/hubble-factory-events.csv and the census pools.json, fetches nothing. A deploy
event's pool is the one contract address in its data. Exits 1 if Hubble names a pool the
census does not hold, or misses one the census holds, and prints every such pool with its
ledger and close time, so a pool deployed in the gap (4 to 22 November) is named.
"""
import csv, json, pathlib, re, sys

here = pathlib.Path(__file__).parent
census = json.loads((here.parent / "2026-11-04-blend-v2-pool-census" / "pools.json").read_text())
known = {p["pool"] for p in census["pools"]}

rows = list(csv.DictReader((here / "raw" / "hubble-factory-events.csv").open()))
topics = {}
deploys = []
for r in rows:
    first = re.findall(r'"symbol"\s*:\s*"([^"]+)"', r["topics_decoded"]) or [r["topics_decoded"]]
    topics[first[0]] = topics.get(first[0], 0) + 1
    if first[0] != "deploy":
        continue
    pools = sorted(set(re.findall(r"C[A-Z2-7]{55}", r["data_decoded"])))
    if len(pools) != 1:
        print(f"UNREADABLE deploy at ledger {r['ledger_sequence']}: {r['data_decoded']}")
        sys.exit(1)
    deploys.append((int(r["ledger_sequence"]), r["closed_at"], pools[0], r["successful"]))

print(f"{len(rows)} factory event(s) in Hubble, by first topic: {dict(sorted(topics.items()))}")
for ledger, closed, pool, ok in sorted(deploys):
    print(f"  deploy  ledger {ledger}  {closed}  {pool}  {'census' if pool in known else 'NOT IN CENSUS'}  successful={ok}")

found = {p for _, _, p, _ in deploys}
extra, missing = sorted(found - known), sorted(known - found)
for p in extra:
    print(f"EXTRA    {p}: deployed by the factory and not in the census")
for p in missing:
    print(f"MISSING  {p}: in the census and not in Hubble")
print(f"\n{len(found)} pool(s) in Hubble, {len(known)} in the census, {len(extra)} extra, {len(missing)} missing")
sys.exit(1 if extra or missing else 0)
