#!/usr/bin/env python3
"""Check the delivery log against the store: was every transition seen live?

    python3 -I scripts/delivery-log/crosscheck.py LOGDIR TRANSITIONS.csv [--until ISO] [--json OUT.json]

summarize.py counts what the log holds. It cannot see a transition the log never received,
and a transition that closed while the logger was disconnected would be exactly that: missing,
not late. This reads the store's own list of transitions, the CSV that
scripts/delivery-replay/export.sql writes on the host, and puts every transition whose later
reading closed while the log ran into one of four classes:

    live       in the log as a live event (counted by summarize.py)
    resumed    in the log only as a replay after a reconnect: delivered, but not timed
    pending    stored too close to the end of the log to have been emitted yet
    missing    not in the log at all

The window starts at the log's first `connected` and ends at --until, by default the later of
the last record in the log and the newest transition in the CSV. Ending at the log's last record
alone would drop, unseen, a transition stored after it, which is the very case this looks for. "pending" is a transition computed less than
PENDING_SECONDS before that end: the API emits on a 15 s poll, so one stored seconds before the
read cannot have reached the log and is not evidence of a loss. Each `missing` row is also
marked with whether its close falls inside a gap between a disconnect and the next connect.

The id is built as the API builds it (internal/api/signals.go, signalID): the asset as CODE:ISSUER
or XLM, the source `horizon`, the methodology version, the later ledger and the kind. It computes
nothing else and fetches nothing. Exit status 1 if any row is missing, or if the log holds a live transition the store does not.
"""
import argparse, csv, datetime as dt, json, pathlib, re

PENDING_SECONDS = 60

p = argparse.ArgumentParser()
p.add_argument("logdir")
p.add_argument("transitions")
p.add_argument("--until")
p.add_argument("--json")
args = p.parse_args()
logdir = pathlib.Path(args.logdir)


def parse(s):
    s = re.sub(r"(\.\d{6})\d+", r"\1", s.replace("Z", "+00:00"))
    return dt.datetime.fromisoformat(s)


# The log: every id, live or resumed, and the last moment anything was written.
live, resumed, last = {}, set(), None
for f in sorted(logdir.glob("[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9].jsonl")):
    for line in f.read_text().splitlines():
        e = json.loads(line)
        at = parse(e["receivedAt"])
        last = max(last, at) if last else at
        if e["resumed"]:
            resumed.add(e["id"])
        else:
            live.setdefault(e["id"], e)

# Connections: the first connect starts the window; each disconnect to the next connect is a gap.
gaps, start, down = [], None, None
for line in (logdir / "connections.jsonl").read_text().splitlines():
    c = json.loads(line)
    at = parse(c["at"])
    last = max(last, at) if last else at
    if c["event"] == "connected":
        start = start or at
        if down:
            gaps.append((down, at))
            down = None
    elif start and not down:
        down = at
store = list(csv.DictReader(open(args.transitions, newline="")))
newest = max((parse(r["later_computed"]) for r in store), default=last)
until = parse(args.until) if args.until else max(last, newest)
if down:
    gaps.append((down, until))


def signal_id(row):
    asset = "XLM" if row["type"] == "native" else f"{row['code']}:{row['issuer']}"
    return f"tag:api.keels.app,2026:{asset}/horizon/{row['methodology_version']}/{row['later_ledger']}/transition"


rows = []
for row in store:
    closed, computed = parse(row["later_closed"]), parse(row["later_computed"])
    if closed < start or closed > until:
        continue
    sid = signal_id(row)
    if sid in live:
        cls = "live"
    elif sid in resumed:
        cls = "resumed"
    elif (until - computed).total_seconds() < PENDING_SECONDS:
        cls = "pending"
    else:
        cls = "missing"
    in_gap = any(a <= closed <= b for a, b in gaps)
    rows.append({"id": sid, "laterClosed": row["later_closed"], "laterComputed": row["later_computed"],
                 "class": cls, "closedInGap": in_gap,
                 "deliverySeconds": live[sid]["deliverySeconds"] if cls == "live" else None})

counts = {k: sum(1 for r in rows if r["class"] == k) for k in ("live", "resumed", "pending", "missing")}
in_store = {r["id"] for r in rows}
not_in_store = sorted(i for i, e in live.items() if e["kind"] == "transition"
                      and start <= parse(e["ledgerClosedAt"]) <= until and i not in in_store)
summary = {
    "window": {"from": start.isoformat(), "until": until.isoformat()},
    "gaps": [{"from": a.isoformat(), "to": b.isoformat(), "seconds": round((b - a).total_seconds(), 3)} for a, b in gaps],
    "storeTransitions": len(rows),
    **counts,
    "liveWithin900s": sum(1 for r in rows if r["class"] == "live" and r["deliverySeconds"] <= 900),
    "liveTransitionsNotInStore": not_in_store,
    "rows": rows,
}

print(f"window {start.isoformat()} to {until.isoformat()}, {len(gaps)} gap(s), "
      f"{sum(g['seconds'] for g in summary['gaps']):.1f} s disconnected")
print(f"store: {len(rows)} transition(s) closed in the window: {counts['live']} live "
      f"({summary['liveWithin900s']} within 900 s), {counts['resumed']} resumed, "
      f"{counts['pending']} pending, {counts['missing']} missing")
for r in rows:
    if r["class"] in ("resumed", "missing"):
        print(f"  {r['class'].upper():<8} closed {r['laterClosed']}{'  in a gap' if r['closedInGap'] else ''}  {r['id']}")
print(f"log: {len(not_in_store)} live transition(s) the store does not hold")
for i in not_in_store:
    print(f"  NOT IN STORE  {i}")
if args.json:
    pathlib.Path(args.json).write_text(json.dumps(summary, indent=2) + "\n")
raise SystemExit(1 if counts["missing"] or not_in_store else 0)
