# Delivery log, SOW 2 Deliverable 3

The target: "every band transition observed during the sprint delivered within the
900-second staleness target". DEC-031 point 4 measures delivery from the ledger close of
the transition's later reading to the moment the API first emits it, and section 4 item 1
records that the API stores that moment nowhere. A stream client's log is therefore the
only evidence there can be, and it covers only the time it was running.

| File | What it does |
|---|---|
| `stream_log.py LOGDIR` | holds `GET /v1/stream` open, writes every event with `deliverySeconds = emittedAt − later.ledgerClosedAt` to `LOGDIR/YYYY-MM-DD.jsonl`, and every connect, error and stop to `LOGDIR/connections.jsonl`. Reconnects with `Last-Event-ID`; events the API replays on a reconnect are marked `"resumed": true` and are not evidence, because their `emittedAt` is the replay time |
| `summarize.py LOGDIR` | live events per kind, how many within 900 s, median, maximum, every event over the target by id, and the share of time the log was connected |
| `crosscheck.py LOGDIR TRANSITIONS.csv` | checks the log against the store: every transition in `scripts/delivery-replay/export.sql`'s CSV whose later reading closed while the log ran is `live`, `resumed`, `pending` (stored too late to be emitted yet) or `missing`, and a live log line the store does not hold is reported too. Exits 1 on either. First used in `docs/evidences/2026-12-08-delivery-log-crosscheck/` |
| `final-reading.sh` | the host's half of the final reading, below: the summary, the store's export and the log archive, with their hashes, into `/srv/app/keel/delivery-log/final/`. Refuses to run before 2026-12-19T00:30:00Z or over a reading already made |
| `../deploy/keel-delivery-log.service` | the systemd unit that runs `stream_log.py` on the host, outside docker compose so a deploy does not stop it. Its header holds the install, which copies both scripts to `/srv/app/keel/delivery-log/` from `origin/main` |

Both scripts are standard library only: `python3 -I` on the host, nothing to install.

## Running it on the host (Al)

The install steps are at the top of `scripts/deploy/keel-delivery-log.service`. Then:

```bash
systemctl status keel-delivery-log
tail -f /srv/app/keel/delivery-log/log/$(date -u +%F).jsonl
python3 -I /srv/app/keel/keel-backend/scripts/delivery-log/summarize.py /srv/app/keel/delivery-log/log
```

## What the log can and cannot show

- **Live only from when it starts.** Transitions of the sprint window (DEC-031 4.3, from
  2026-11-21) that closed before the logger connected were never delivered live. They fall
  under the SOW's replay clause, and listing them needs `/history` or the store; that is the
  Week 4 evidence step, not this log.
- **A gap is recorded, not hidden.** `connections.jsonl` holds every connect and every
  failure, and `summarize.py` reports the connected share. A transition that happened during
  a gap is delivered to the log as `resumed` on reconnect and is not counted as live.
- **The clock is the API's.** `emittedAt` and `ledgerClosedAt` are both read from the event,
  so this client's clock does not enter `deliverySeconds`. `receivedAt` is this client's and
  is kept only to show when the line was written.
- **Through Cloudflare.** On the host it reads `https://api.keels.app/v1/stream` like any other
  reader, so it also proves the stream reaches a public client.

**Running on the host since 2026-12-03T10:33:57Z** (its first `connected` line), as the
`keel-delivery-log` service under user `ubuntu`, logging to `/srv/app/keel/delivery-log/log/`.
Live evidence starts there.

Tested against production on 3 December 2026: a 70 second connection held on the heartbeat,
and a reconnect with a `Last-Event-ID` replayed two missed XLM transitions, both marked
`resumed`.

## The final reading, after the sprint (Al, then Claude)

DEC-031 point 3 bounds the sprint at 2026-12-18T23:59:59Z. Read after **2026-12-19T00:30:00Z**
(07:30 in Jakarta), so the last transitions of 18 December have been stored and emitted. The
steps are those of the interim reading of 8 December
(`docs/evidences/2026-12-08-delivery-log-crosscheck/`).

**1. On the host, by the host.** `scripts/deploy/keel-delivery-log-final.timer` runs
`final-reading.sh` once at 2026-12-19T00:30:00Z, and at the next boot if the host was down then.
Al installs it once, any day before (the steps are in the header of
`scripts/deploy/keel-delivery-log-final.service`), and afterwards, on any later day, copies
`/srv/app/keel/delivery-log/final/` off the host. Nothing is lost by copying it late: the
window is cut at the sprint's end in step 2, not by the date of the copy.

By hand instead, if the timer was not installed or did not run (`run.log` and
`systemctl status keel-delivery-log-final` say which). Read only; nothing is stopped or written
outside the home directory.

```bash
sudo python3 -I /srv/app/keel/delivery-log/summarize.py /srv/app/keel/delivery-log/log \
  --json ~/delivery-summary-final.json

# The store's transitions of the sprint. As keel-deployer, never `sudo git`: a root-owned
# object in .git fails the next deploy (scripts/deploy/RUNBOOK.md section 3.5).
R=/srv/app/keel/keel-backend
sudo -u keel-deployer git -C $R fetch -q origin main
sudo -u keel-deployer git -C $R show origin/main:scripts/delivery-replay/export.sql \
  | docker exec -i keel-prod-postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -X -q -v ON_ERROR_STOP=1' \
  > ~/transitions-sprint-final.csv
wc -l ~/transitions-sprint-final.csv

sudo tar -czf ~/delivery-log-final.tgz -C /srv/app/keel/delivery-log log
sudo chown "$USER" ~/delivery-summary-final.json ~/transitions-sprint-final.csv ~/delivery-log-final.tgz
```

Copy the three files off the host (`scp`) and keep them unedited.

**2. The check (Claude, or anyone with Python 3).** From the repository root, into
`docs/evidences/2026-12-19-delivery-log-sprint-final/`:

```bash
E=docs/evidences/2026-12-19-delivery-log-sprint-final
mkdir -p $E/raw && cp <the three files> $E/raw/
mkdir -p /tmp/dlog && tar -xzf $E/raw/delivery-log-final.tgz -C /tmp/dlog
python3 -I scripts/delivery-log/crosscheck.py /tmp/dlog/log $E/raw/transitions-sprint-final.csv \
  --until 2026-12-18T23:59:59Z --json $E/crosscheck.json > $E/crosscheck.txt
```

`--until` is the sprint's end, so a transition closed after it is out of the window even though
the log and the export hold it. The sprint's transitions that closed before the log started,
2026-12-03T10:33:57Z, are the replay's 251; the final evidence checks that the export's rows before
that moment are still those 251, as the interim one did, so that every transition of the sprint
is shown delivered either by the replay or live.
