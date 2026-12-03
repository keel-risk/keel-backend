#!/usr/bin/env python3
"""Collect the collapse markers of every monitored asset over its full recorded history.

SOW 2, Deliverable 2: "markers computed for every monitored asset over its full recorded
history". Run from the repository root, AFTER the marker code is deployed:

    python3 scripts/collapse-evidence/build.py docs/evidences/<dir>
    python3 scripts/collapse-evidence/build.py <dir> --api http://127.0.0.1:3098/v1

It READS the public API and writes the evidence directory. It computes no event: every
marker in the output is what `/history` returned. What it adds is bookkeeping (one row per
event, deduplicated across windows) and one consistency check against the feed.

WHY WINDOWS AND NOT ONE CALL. Without a window, `/history` returns the newest stored readings
(at most 5000) and the events that overlap THEIR range, so an event older than that range is
not returned. With a window, the API computes events over the whole series and returns those
whose extent overlaps the window (13-collapse-timeline.md section 9, DEC-003 17.6). So this
walks 90 day windows, the contract's maximum, from the newest ledger back to a floor, and
takes the union. `resolution=day` keeps each response small; points do not affect events.

THE FLOOR IS AN ASSUMPTION, AND IT IS CHECKED. `--floor-ledger` (default 60,000,000, about
1 January 2026) must lie below the first `horizon` reading Keel holds. The script records each
asset's earliest returned point, and fails if any asset has a point in the oldest window,
because then history may reach below the floor.

THE FEED CHECK. Every transition into CRITICAL on `/feed.atom` (the last seven days) must be
either the entry of an event (same two ledgers) or a reading inside an event that was already
open (DEC-030 4.6). The feed pairs readings in SQL (internal/store/transitions.go) and the
events come from domain.CollapseEvents, so a disagreement between the two is a finding.

Requests are spaced to stay under the public limit of 60 a minute.
"""
import argparse, csv, json, pathlib, sys, time, urllib.request
import xml.etree.ElementTree as ET

p = argparse.ArgumentParser()
p.add_argument("out")
p.add_argument("--api", default="https://api.keels.app/v1")
p.add_argument("--floor-ledger", type=int, default=60_000_000)
p.add_argument("--spacing", type=float, default=1.1, help="seconds between requests")
args = p.parse_args()

API = args.api.rstrip("/")
WINDOW = 1_555_200  # the contract's 90 day maximum, in ledgers
out = pathlib.Path(args.out)
raw = out / "raw"
(raw / "history").mkdir(parents=True, exist_ok=True)
requests = 0


def get(path):
    global requests
    if requests:
        time.sleep(args.spacing)
    requests += 1
    req = urllib.request.Request(API + path, headers={"User-Agent": "curl/8 keel-evidence"})
    with urllib.request.urlopen(req, timeout=90) as r:
        return r.read().decode()


def asset_id(a):
    return "XLM" if a["type"] == "native" else f'{a["code"]}:{a["issuer"]}'


# 1. what is running, and does it serve markers at all
health = get("/health")
(raw / "health.json").write_text(health)
health = json.loads(health)
read_at = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
(raw / "read-at.txt").write_text(read_at + "\n")

# 2. every monitored asset, as the API lists it
body = get("/assets?limit=200")
(raw / "assets.json").write_text(body)
items = json.loads(body)["items"]
top = health["latestScanLedgerSeq"]

windows = []
hi = top
while hi > args.floor_ledger:
    lo = max(args.floor_ledger, hi - WINDOW + 1)
    windows.append((lo, hi))
    hi = lo - 1
oldest_window = windows[-1]

# 3. the windows of every asset
events = {}        # (asset id, entry at) -> event
per_asset = []
rule = None
for it in items:
    aid, qid = asset_id(it["asset"]), asset_id(it["quote"])
    record = {"asset": aid, "quote": qid, "windows": []}
    earliest = None
    for lo, hi in windows:
        resp = json.loads(get(f"/asset/{aid}/history?quote={qid}&from={lo}&to={hi}&resolution=day"))
        if "collapseEvents" not in resp:
            sys.exit(f"{aid}: /history carries no collapseEvents. Is the marker code deployed?")
        rule = rule or resp["collapseRule"]
        pts = resp["points"]
        if pts:
            first = pts[0]["ledgerSeq"]
            earliest = first if earliest is None else min(earliest, first)
        record["windows"].append({"from": lo, "to": hi, "points": len(pts),
                                  "dataSource": resp["dataSource"],
                                  "methodologyVersion": resp["methodologyVersion"],
                                  "collapseEvents": resp["collapseEvents"]})
        for e in resp["collapseEvents"]:
            events[(aid, e["entry"]["atLedgerSeq"])] = e
    record["earliestPoint"] = earliest
    if earliest is not None and earliest <= oldest_window[1]:
        sys.exit(f"{aid}: a point at ledger {earliest} lies in the oldest window. "
                 f"History may reach below --floor-ledger {args.floor_ledger}; lower it.")
    safe = aid.replace(":", "-")[:24]
    (raw / "history" / f"{safe}.json").write_text(json.dumps(record, indent=1) + "\n")
    per_asset.append(record)
    print(f"{aid[:20]:20} {sum(w['points'] for w in record['windows']):5} day points, "
          f"{sum(1 for k in events if k[0] == aid)} event(s)", file=sys.stderr)

(raw / "collapse-rule.json").write_text(json.dumps(rule, indent=1) + "\n")

# 4. one row per event
def b(m, k):
    return "" if m is None or m.get(k) is None else m[k]

rows = sorted(events.items(), key=lambda kv: (kv[0][0], kv[0][1]))
with open(out / "collapse-events.csv", "w", newline="") as f:
    w = csv.writer(f)
    w.writerow(["asset", "openAtStart", "ongoing",
                "entryAfterLedger", "entryAfterClosedAt", "entryAtLedger", "entryAtClosedAt",
                "exitAfterLedger", "exitAfterClosedAt", "exitAtLedger", "exitAtClosedAt",
                "exitQualifiedLedger", "exitQualifiedClosedAt", "longestGapSeconds", "longGap"])
    for (aid, _), e in rows:
        en, ex = e["entry"], e["exit"]
        w.writerow([aid, e["openAtStart"], e["ongoing"],
                    b(en, "afterLedgerSeq"), b(en, "afterLedgerClosedAt"),
                    en["atLedgerSeq"], en["atLedgerClosedAt"],
                    b(ex, "afterLedgerSeq"), b(ex, "afterLedgerClosedAt"),
                    b(ex, "atLedgerSeq"), b(ex, "atLedgerClosedAt"),
                    b(e, "exitQualifiedLedgerSeq"), b(e, "exitQualifiedLedgerClosedAt"),
                    b(e, "longestGapSeconds"), e["longGap"]])

with open(out / "assets-summary.csv", "w", newline="") as f:
    w = csv.writer(f)
    w.writerow(["asset", "quote", "earliestPoint", "windows", "events", "ongoing", "openAtStart"])
    for r in per_asset:
        mine = [e for (a, _), e in events.items() if a == r["asset"]]
        w.writerow([r["asset"], r["quote"], r["earliestPoint"] or "", len(r["windows"]), len(mine),
                    sum(e["ongoing"] for e in mine), sum(e["openAtStart"] for e in mine)])

# 5. the feed check
atom = get("/feed.atom")
(raw / "feed.atom").write_text(atom)
ns = {"a": "http://www.w3.org/2005/Atom"}
checked, entries, inside, unmatched = 0, 0, 0, []
for entry in ET.fromstring(atom).findall("a:entry", ns):
    ev = json.loads(entry.find("a:content", ns).text)
    if ev["kind"] != "transition" or ev["later"]["band"] != "CRITICAL":
        continue
    checked += 1
    aid = asset_id(ev["asset"])
    after, at = ev["earlier"]["ledgerSeq"], ev["later"]["ledgerSeq"]
    mine = [e for (a, _), e in events.items() if a == aid]
    if any(e["entry"]["atLedgerSeq"] == at and e["entry"]["afterLedgerSeq"] == after for e in mine):
        entries += 1
        continue
    end = lambda e: e["exit"]["atLedgerSeq"] if e["exit"] else float("inf")
    if any(e["entry"]["atLedgerSeq"] < at < end(e) for e in mine):
        inside += 1
        continue
    unmatched.append(f"{aid} {after} -> {at}")

summary = {
    "readAt": read_at,
    "api": API,
    "buildRevision": health.get("buildRevision"),
    "methodologyVersion": health.get("methodologyVersion"),
    "latestScanLedgerSeq": top,
    "floorLedger": args.floor_ledger,
    "windowsPerAsset": len(windows),
    "assets": len(items),
    "assetsWithEvents": len({a for a, _ in events}),
    "events": len(events),
    "ongoing": sum(e["ongoing"] for e in events.values()),
    "openAtStart": sum(e["openAtStart"] for e in events.values()),
    "longGap": sum(e["longGap"] for e in events.values()),
    "feedTransitionsIntoCritical": checked,
    "feedMatchedAsEntry": entries,
    "feedInsideAnOpenEvent": inside,
    "feedUnmatched": unmatched,
    "requests": requests,
}
(out / "summary.json").write_text(json.dumps(summary, indent=1) + "\n")
print(json.dumps(summary, indent=1))
if unmatched:
    sys.exit(f"{len(unmatched)} feed transition(s) into CRITICAL match no event: a finding")
