#!/usr/bin/env python3
"""Log every event of GET /v1/stream with its delivery time, for SOW 2 Deliverable 3.

The target: "every band transition observed during the sprint delivered within the
900-second staleness target". DEC-031 point 4 measures it from the ledger close of the
transition's later reading to its publication, and section 4 item 1 reads publication as the
moment the API first emits the event: the stream stamps `emittedAt`, and the API stores it
nowhere (internal/api/CLAUDE.md rule 1). So this log IS the evidence, and it only covers the
time it was running.

    python3 -I scripts/delivery-log/stream_log.py LOGDIR
    python3 -I scripts/delivery-log/stream_log.py LOGDIR --api http://127.0.0.1:3098/v1

Runs until stopped. Writes one JSON line per event to LOGDIR/YYYY-MM-DD.jsonl (UTC day of
receipt), and one line per connection, disconnection and error to LOGDIR/connections.jsonl,
so a gap in coverage is in the record rather than inferred from silence.

LIVE OR RESUMED. On reconnect it sends Last-Event-ID (kept in LOGDIR/last-event-id), and the
API first replays what was missed from its seven day window, then writes `: connected`, then
live events (internal/api/signals.go, handleSignalStream). A replayed event is stamped with
the time of the replay, so its `emittedAt` is NOT a first emission: those lines carry
"resumed": true and their delivery time is not evidence of the target. Only "resumed": false
lines are. The first connection sends no Last-Event-ID, so nothing before it is replayed.

Each line: receivedAt (this client's clock), the event id and kind, the asset, the later
reading's ledger, ledgerClosedAt and computedAt, the stream's emittedAt, and
deliverySeconds = emittedAt - ledgerClosedAt, the DEC-031 quantity. emittedAt and
ledgerClosedAt are both the API's, so this client's clock does not enter it.

Standard library only, so it runs on the host with nothing to install. One stream
counts against the API's cap of 5 per address.
"""
import argparse, datetime as dt, json, pathlib, re, signal, sys, time, urllib.error, urllib.request

p = argparse.ArgumentParser()
p.add_argument("logdir")
p.add_argument("--api", default="https://api.keels.app/v1")
p.add_argument("--max-backoff", type=float, default=60.0)
args = p.parse_args()

API = args.api.rstrip("/")
logdir = pathlib.Path(args.logdir)
logdir.mkdir(parents=True, exist_ok=True)
state = logdir / "last-event-id"
TARGET = 900


def now():
    return dt.datetime.now(dt.timezone.utc)


def iso(t):
    return t.isoformat(timespec="milliseconds").replace("+00:00", "Z")


def parse(s):
    # Go writes up to nine fractional digits and fromisoformat reads at most six; the
    # dropped nanoseconds are far below the 900 s this measures.
    s = re.sub(r"(\.\d{6})\d+", r"\1", s.replace("Z", "+00:00"))
    return dt.datetime.fromisoformat(s)


def append(path, record):
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(record, separators=(",", ":")) + "\n")
        f.flush()


def connection(event, **detail):
    append(logdir / "connections.jsonl", {"at": iso(now()), "event": event, **detail})


def record(data, resumed):
    received = now()
    ev = json.loads(data)
    later = ev["later"]
    line = {
        "receivedAt": iso(received),
        "id": ev["id"],
        "kind": ev["kind"],
        "asset": ev["asset"]["code"] + (":" + ev["asset"]["issuer"] if ev["asset"].get("issuer") else ""),
        "earlierBand": (ev.get("earlier") or {}).get("band"),
        "laterBand": later["band"],
        "laterLedgerSeq": later["ledgerSeq"],
        "ledgerClosedAt": later["ledgerClosedAt"],
        "computedAt": later["computedAt"],
        "emittedAt": ev.get("emittedAt"),
        "resumed": resumed,
    }
    if ev.get("emittedAt"):
        delivery = (parse(ev["emittedAt"]) - parse(later["ledgerClosedAt"])).total_seconds()
        line["deliverySeconds"] = round(delivery, 3)
        line["withinTarget"] = delivery <= TARGET
    append(logdir / f"{received:%Y-%m-%d}.jsonl", line)
    state.write_text(ev["id"])
    tag = "resumed" if resumed else "live"
    print(f"{line['receivedAt']} {tag} {ev['kind']} {line['asset'].split(':')[0]} "
          f"{line['earlierBand']}->{line['laterBand']} delivery {line.get('deliverySeconds')} s", flush=True)


def stream_once():
    headers = {"Accept": "text/event-stream", "User-Agent": "keel-delivery-log"}
    last = state.read_text().strip() if state.exists() else ""
    if last:
        headers["Last-Event-ID"] = last
    req = urllib.request.Request(API + "/stream", headers=headers)
    # The API sends a heartbeat every 30 s, so 90 s of silence is a dead connection.
    with urllib.request.urlopen(req, timeout=90) as resp:
        connection("connected", status=resp.status, lastEventId=last or None)
        resumed = bool(last)
        data = []
        for raw in resp:
            line = raw.decode("utf-8").rstrip("\r\n")
            if line == "":
                if data:
                    record("\n".join(data), resumed)
                data = []
                continue
            if line.startswith(":"):
                if line.strip() == ": connected":
                    resumed = False
                continue
            field, _, value = line.partition(":")
            value = value[1:] if value.startswith(" ") else value
            if field == "data":
                data.append(value)
    connection("closed by server")


# systemd stops a service with SIGTERM. Handled like Ctrl-C, so the stop is recorded and
# the coverage in connections.jsonl ends where the logging did.
signal.signal(signal.SIGTERM, lambda *_: (_ for _ in ()).throw(KeyboardInterrupt()))


def run():
    backoff = 1.0
    while True:
        started = time.monotonic()
        try:
            stream_once()
        except urllib.error.HTTPError as e:
            connection("http error", status=e.code, body=e.read(300).decode("utf-8", "replace"))
        except Exception as e:  # a network failure must not end the log
            connection("error", error=f"{type(e).__name__}: {e}")
        # A connection that lasted a while resets the backoff; a refused one doubles it.
        backoff = 1.0 if time.monotonic() - started > 120 else min(backoff * 2, args.max_backoff)
        time.sleep(backoff)


try:
    run()
except KeyboardInterrupt:
    connection("stopped")
