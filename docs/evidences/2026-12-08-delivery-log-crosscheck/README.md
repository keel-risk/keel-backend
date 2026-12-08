# Every transition of the sprint so far, delivered within 900 seconds: the live log checked against the store

**Date:** 8 December 2026, read at about 17:07 UTC
**Zone:** `docs/evidences/` (YELLOW)
**Status:** DRAFT. Al read the host and copied the files; Claude made the check and wrote this
file; Al reviews. **This is not the final reading.** The sprint ends on 18 December 2026; the
same steps are run again after it and recorded beside this one.
**For:** SOW 2, Deliverable 3: "every band transition observed during the sprint delivered within
the 900-second staleness target, or, if none occurs, delivery demonstrated with transitions
replayed from recorded history" (DEC-031 point 4 and 4.3).

## Result

| Sprint transitions, later reading closed from 2026-11-21T00:00:00Z | Count | Within 900 s | How it is shown |
|---|---:|---:|---|
| Closed before the live log started (2026-12-03T10:33:57Z) | 251 | **251** | replay, `2026-12-03-delivery-replay-sprint/`, rerun on the merged code |
| Closed while the log ran, to 2026-12-08T16:27:49Z | 140 | **140** | live: every one of them is in the log as a live event |
| **All transitions the store holds for the sprint to that moment** | **391** | **391** | |

**Nothing is missing and nothing is counted twice.** The store's export holds 391 transitions. The
251 that closed before the log started are, row for row, the 251 of the 3 December export and the
251 the replay delivered (matched by asset and later ledger). None closed between the replay's
last row (07:44:24Z) and the log's start. Each of the other 140 is in the log by the id the API
gives it, received live, and the log holds no live transition the store does not.

Live delivery: median 14.7 s, maximum 40.9 s. The log was disconnected 11 times for 88.2 s in
all; no transition closed during any of those gaps, and none was received only as a replay after a
reconnect.

## How it was read

Al, on the host, 8 December 2026 at about 17:07 UTC, with the commands this repository gives:

| File | Made by | Unedited |
|---|---|---|
| `raw/delivery-summary.json` | `summarize.py /srv/app/keel/delivery-log/log --json` | yes |
| `raw/transitions-sprint.csv` | `scripts/delivery-replay/export.sql` in `keel-prod-postgres`, `BEGIN READ ONLY`, read from `origin/main` as `keel-deployer` | yes, 391 rows |
| `raw/delivery-log.tgz` | `tar -czf` of `/srv/app/keel/delivery-log/log`: one `.jsonl` per day from 3 to 8 December, `connections.jsonl`, `last-event-id` | yes |

Claude, on 9 December 2026:

```bash
mkdir x && tar -xzf raw/delivery-log.tgz -C x
python3 -I scripts/delivery-log/crosscheck.py x/log raw/transitions-sprint.csv --json crosscheck.json > crosscheck.txt
```

`summarize.py` run on the extracted log gives the same counts as `raw/delivery-summary.json`, so
the archive is the log the summary read.

`crosscheck.py` is new with this file. It puts every store transition whose later reading closed
while the log ran into one class: **live**, **resumed** (only in the log as a replay after a
reconnect, delivered but not timed), **pending** (stored under 60 s before the end of the window,
so it could not have been emitted yet) or **missing**. It was checked on altered copies before it
was used: with one live line removed from the log it reports that transition `MISSING` and exits
1, and with a transition added to the store seconds before the end it reports it `pending`.

## Collapse kinds

`raw/delivery-summary.json` also holds 21 live `collapse_entry` and `collapse_exit` events, 10 of
them within 900 s. All 11 over 900 s are exits, at 3,610 to 4,511 s. An exit is announced at the
reading that qualifies it under DEC-030, about T = 1 hour after the first clean reading, and the
900 s target is stated for transitions only (DEC-031 point 4). `internal/api`
`TestHubEmitsACollapseExitOnceAtTheReadingItQualifies` pins that behaviour.

## What this does not show

- **The days after 8 December.** The final reading after 18 December extends the same check to
  the sprint's end.
- **The network for the replayed 251.** Their delivery was measured on a loopback replay; the
  live 140 were read through Cloudflare and nginx like any client.

## SHA-256

```
80ac564e668622f98e55793783fe35f72fab48f9214307de9189f4be0d2ee325  raw/delivery-log.tgz
f6a7968a9f1f00b9cc360a58b464ce4de90ee5e3fbcc7636089b3ae2459722ca  raw/delivery-summary.json
c169f8ff82c05d8e50370759c635ba3806ef1bc19e996829f8e5ef6de1e616cb  raw/transitions-sprint.csv
fc0bff6568b709b07331b73edfbf9e26537ca40d15e0d23bafbd129270e0a291  crosscheck.json
ef5005590fd81b8c6a9e6d2946f9808c04736c7675ed1ff2407a64cc6558ca9b  crosscheck.txt
```
