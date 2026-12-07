#!/usr/bin/env python3
"""Check that every collapse event the feed publishes is the event /history sends.

SOW 2, Deliverable 3: the feed and the stream announce collapse entries and exits under the
DEC-030 rule, and docs/methodology/13-collapse-timeline.md section 11.2 says each carries the
brackets /history sends for the same event. Run from the repository root:

    python3 scripts/collapse-evidence/feed_matches_history.py <evidence dir>

It reads two files already saved in <dir>/raw/ and fetches nothing:

    feed-collapse.atom   GET /v1/feed.atom?kind=collapse_entry,collapse_exit
    history-<CODE>-<ISSUER prefix>.json   GET /v1/asset/{id}/history for each asset compared

For each feed event of an asset whose history file is present, it finds the /history event
with the same entry ledger and requires: the same `later` ledger (the entry's `at` for an
entry, the exit's `at` for an exit), the same `earlier` ledger (the marker's `after`), and the
same `collapseEvent` object, member for member. It compares strings and integers as sent and
computes nothing. Exit status 1 on any mismatch.
"""
import html, json, pathlib, re, sys

out = pathlib.Path(sys.argv[1])
raw = out / "raw"
body = (raw / "feed-collapse.atom").read_text()
events = [json.loads(html.unescape(b)) for b in re.findall(r'<content type="application/json">(.*?)</content>', body, re.S)]

histories = {}
for f in sorted(raw.glob("history-*.json")):
    h = json.loads(f.read_text())
    key = (h["asset"]["code"], h["asset"].get("issuer") or "")
    histories[key] = {e["entry"]["atLedgerSeq"]: e for e in h["collapseEvents"]}

checked = mismatched = 0
for e in sorted(events, key=lambda e: e["id"]):
    key = (e["asset"]["code"], e["asset"].get("issuer") or "")
    if key not in histories:
        continue
    checked += 1
    ev = e["collapseEvent"]
    h = histories[key].get(ev["entry"]["atLedgerSeq"])
    if h is None:
        print(f"MISMATCH {e['id']}: no /history event with entry at ledger {ev['entry']['atLedgerSeq']}")
        mismatched += 1
        continue
    marker = h["entry"] if e["kind"] == "collapse_entry" else h["exit"]
    earlier = (e["earlier"] or {}).get("ledgerSeq")
    problems = []
    if marker is None:
        problems.append("the /history event has no exit")
    else:
        if e["later"]["ledgerSeq"] != marker["atLedgerSeq"]:
            problems.append(f"later {e['later']['ledgerSeq']} != at {marker['atLedgerSeq']}")
        if earlier != marker["afterLedgerSeq"]:
            problems.append(f"earlier {earlier} != after {marker['afterLedgerSeq']}")
    if json.dumps(ev, sort_keys=True) != json.dumps(h, sort_keys=True):
        problems.append("collapseEvent differs from /history's")
    if problems:
        print(f"MISMATCH {e['id']}: " + "; ".join(problems))
        mismatched += 1
    else:
        print(f"match    {e['kind']:<15} {e['asset']['code']:<6} later {e['later']['ledgerSeq']} at {e['later']['ledgerClosedAt']}")

print(f"\n{len(events)} collapse events in the feed, {checked} of assets with a history file, {mismatched} mismatched")
sys.exit(1 if mismatched else 0)
