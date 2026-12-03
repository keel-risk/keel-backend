#!/usr/bin/env python3
"""Summarise a delivery log written by stream_log.py, against DEC-031's 900 seconds.

    python3 -I scripts/delivery-log/summarize.py LOGDIR [--json OUT.json]

Reads LOGDIR/YYYY-MM-DD.jsonl and LOGDIR/connections.jsonl and prints, for the
`transition` kind (the kind DEC-031 point 4 states the target for) and separately for
the collapse kinds: how many events were received live, how many within 900 s, the
median and the maximum delivery, and every event over the target by id. It also prints
how long the log was connected, from connections.jsonl, because a transition that
happened while the logger was down was not observed live and the evidence has to say so
rather than count it as delivered.

It computes nothing the log does not hold. Which sprint transitions were never seen
live, and so fall under the SOW's replay clause (DEC-031 4.3), needs the store or
/history and is a separate step.
"""
import argparse, datetime as dt, json, pathlib, re, statistics

p = argparse.ArgumentParser()
p.add_argument("logdir")
p.add_argument("--json")
args = p.parse_args()
logdir = pathlib.Path(args.logdir)
TARGET = 900


def parse(s):
    s = re.sub(r"(\.\d{6})\d+", r"\1", s.replace("Z", "+00:00"))
    return dt.datetime.fromisoformat(s)


events = {}
for f in sorted(logdir.glob("[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9].jsonl")):
    for line in f.read_text().splitlines():
        e = json.loads(line)
        if e["resumed"]:
            continue
        # The first live emission of an id is the one that counts; a later copy can
        # only come from a resume and is already excluded above.
        events.setdefault(e["id"], e)

# Coverage: the time between each `connected` and the next record of any other kind.
connected, covered, first, last = None, 0.0, None, None
conns = logdir / "connections.jsonl"
for line in (conns.read_text().splitlines() if conns.exists() else []):
    c = json.loads(line)
    at = parse(c["at"])
    first = first or at
    last = at
    if c["event"] == "connected":
        connected = connected or at
    elif connected:
        covered += (at - connected).total_seconds()
        connected = None
if connected:
    now = dt.datetime.now(dt.timezone.utc)
    covered += (now - connected).total_seconds()
    last = now


def report(name, rows):
    d = [r["deliverySeconds"] for r in rows if "deliverySeconds" in r]
    over = [r for r in rows if r.get("deliverySeconds", 0) > TARGET]
    out = {
        "events": len(rows),
        "withinTarget": sum(1 for x in d if x <= TARGET),
        "overTarget": [{"id": r["id"], "deliverySeconds": r["deliverySeconds"]} for r in over],
        "medianSeconds": statistics.median(d) if d else None,
        "maxSeconds": max(d) if d else None,
    }
    print(f"{name}: {out['events']} live, {out['withinTarget']} within {TARGET} s, "
          f"median {out['medianSeconds']} s, max {out['maxSeconds']} s")
    for r in over:
        print(f"  OVER {r['deliverySeconds']} s  {r['id']}")
    return out


summary = {
    "loggedFrom": first.isoformat() if first else None,
    "loggedTo": last.isoformat() if last else None,
    "connectedSeconds": round(covered),
    "spanSeconds": round((last - first).total_seconds()) if first else 0,
    "transition": report("transition", [e for e in events.values() if e["kind"] == "transition"]),
    "collapse": report("collapse_entry and collapse_exit",
                       [e for e in events.values() if e["kind"] != "transition"]),
}
span = summary["spanSeconds"]
print(f"connected {summary['connectedSeconds']} s of {span} s"
      + (f" ({100 * summary['connectedSeconds'] / span:.2f}%)" if span else ""))
if args.json:
    pathlib.Path(args.json).write_text(json.dumps(summary, indent=2) + "\n")
