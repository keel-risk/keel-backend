# SOW 2, Deliverable 3, Part 1: decision sheet for the risk signal distribution

**Status:** ANSWERED by Al, 3 December 2026: every recommendation taken (section K). **Section L
corrects Claude's B1 table the same day**: b holds without changing the scan. The definitions of A1
and B1 go into DEC-031, PROPOSED until Al accepts it. Claude wrote this sheet
on 3 December 2026; every choice in it is Al's.
**Date:** 3 December 2026 (Jakarta), Week 3 begins 5 December (decision sheet of Deliverable 1,
section G3).
**Purpose:** put every choice the feed, the stream and the keel-mcp release need in one place,
with what each changes, before any of them is built. Answer by number; "take the
recommendation" is a valid answer for any item.
**What Claude does after the answers:** drafts the contract change under DEC-003 (new paths, new
schemas, examples, mocks), then the handlers, then the keel-mcp tools. Anything that is a
methodology definition (what counts as a transition, what the 900 second target measures) goes
into a DEC drafted for Al to accept first (DEC-026). Nothing under section I is Claude's.

## 0. What the SOW asks

From `Docs/Keel SOW 2 Instawards Statement of Work.docx`, Deliverable 3:

- **publish band transitions per asset** through channels that need no registration: an
  **RSS/Atom feed** and a **Server-Sent Events stream**, both served from the existing read-only
  API;
- **extend keel-mcp** with tools that return Deliverable 1 and Deliverable 2 figures **exactly as
  the API sends them**, and **publish keel-mcp under a scoped npm name**;
- success targets: feed and stream **live on the public API**; **every band transition observed
  during the sprint delivered within the 900-second staleness target**, or, if none occurs,
  delivery demonstrated with transitions replayed from recorded history; **at least three new
  keel-mcp tools** with a **recorded agent session whose figures match the API response byte for
  byte**.

Week 3 (5 to 11 December): the feed and stream, the keel-mcp tools and release, the timeline in
the asset view. Week 4 (12 to 18 December): error handling and rate limits on public endpoints,
regression tests, demo recording, evidence.

DEC-030 point 9 already settles one thing: the feed announces collapse entries and exits under
the DEC-030 rule, and other band changes as plain transitions. Its section 6 item 4 leaves the
feed's format, cadence and asset coverage open. That is this sheet.

## 1. What production looks like (measured, not assumed)

Read from `https://api.keels.app` on 2 December 2026 around 19:40 UTC: `GET /v1/asset/{id}/history`
for all 85 monitored assets, without a window, up to 2,000 readings each (170,000 readings,
7 November to 2 December).

| Fact | Value |
|---|---|
| Band changes between consecutive readings, whole span | 432 |
| Last 7 days | **116, about 17 a day**, on 8 of 85 assets |
| Last 24 hours | 20, on 3 assets |
| The noisiest asset | **BTC, 71 of the 116**, almost all CRITICAL to HIGH and back |
| Most common changes, 7 days | CRITICAL to HIGH 41, HIGH to CRITICAL 40, HIGH to MEDIUM 8, MEDIUM to HIGH 8 |
| Into CRITICAL / out of CRITICAL, 7 days | 46 / 48 |
| Scan cadence | `keel-scan -interval 15m` (`docker-compose.prod.yml`); one round measured at about 3 minutes on 2 December (`docs/evidences/2026-12-02-blend-exposure-production/`) |

Other facts the answers depend on:

- **NFR-1** (`docs/context/Keel_PRD.md`): "Live metric freshness: at most 15 minutes behind the
  latest ledger." That is the 900 seconds.
- **`X-Keel-Staleness-Seconds` does not measure that.** It is `computedAt − ledgerClosedAt` of
  the reading, a property of the record and not of the moment it is served
  (`internal/api/api.go`, `setStaleness`, which says so and records it as handoff item 18,
  unresolved).
- **`/v1/health` reads `degraded` while a scan round runs**, roughly a fifth of the time,
  observed for one round on 2 December. A feed consumer that also watches health will see it.
- **Cloudflare blocks some User-Agents.** On 2 December, `Python-urllib/3.12` got HTTP 403 from
  `cf-ray ...-SIN`; `node`, an empty User-Agent and `Feedly/1.0` got 200. A feed reader or agent
  written in Python's standard library is refused before it reaches the API.
- **nginx closes an idle proxied response after 65 seconds** (`proxy_read_timeout 65s`,
  `scripts/deploy/nginx-keel.conf`). A stream that sends nothing for 65 seconds is cut.
- **There is no rate limit anywhere today.** The API has none, and `nginx-keel.conf` has no
  `limit_req`. The contract already declares `429 RateLimited` on most paths.
- **keel-mcp:** `@keel-official/mcp` is published at **0.1.0** only. The repository moved to
  `keel-risk/keel-mcp`; its `package.json` reads `0.2.0`, still named `@keel-official/mcp`, with
  `mcpName` `io.github.Keel-Official/keel-mcp`. Of its tools, **one was added since the sprint
  started**: `get_exposures`, 1 December 2026, on the unmerged branch `feat/get-exposures`.

## A. What a band transition is

**A1. The definition.** The recommendation transcribes DEC-030's series rather than inventing a
second one.

| | A (Claude recommends) | B |
|---|---|---|
| A transition is | two consecutive stored readings **of one series** (asset, `data_source`, `methodology_version`; DEC-030 point 1) whose bands differ, dated by the later reading as the bracket (earlier, later) | the same, across series |
| Source | `horizon` only: the live readings | every source, reconstructions included |
| Why | a methodology boundary is not a market event (DEC-030 point 1), and `offers-implied` rows are reconstructions of February, not news | none that survives DEC-030 point 1 |

**A2. Is this a methodology definition?** Claude reads it as one, because a reader acts on it and
the 900 second target is measured against it. So A1, A3 and B1 go into a short DEC for Al to
accept, and the code waits for it. If Al reads it as a contract detail, it goes in DEC-003
instead and nothing waits.

**A3. Noise.** DEC-030 point 9 already publishes every plain transition, so BTC's ten a day are in
the feed. The choice is only what a consumer can filter.

| | A (Claude recommends) | B |
|---|---|---|
| Feed and stream | every transition and every collapse entry and exit, with `?asset=` and `?kind=` filters (`kind` one of `transition`, `collapse_entry`, `collapse_exit`) | a separate feed of collapse events only, and the full feed beside it |
| Why | one feed, one rule, and a consumer who wants only collapses asks for them; no second set of URLs to keep in agreement | two URLs that can drift |

## B. The 900 second target

**B1. Which clock.** "Delivered within the 900-second staleness target" can be measured three
ways, and the answer decides whether the scan cadence changes.

| | Measured from | To | Holds today? | Cost |
|---|---|---|---|---|
| a | the reading being **stored** (`computedAt`) | the entry appearing in the feed and the event leaving the stream | yes, if the API polls the store every 30 s or faster | none beyond the poll |
| b (Claude recommends) | the **ledger close** of the reading that shows the change (`ledgerClosedAt`) | the same | **no, at worst**: a change just after a scan starts waits up to 15 minutes for the next round, plus about 3 minutes of round, plus the poll | `keel-scan` moves from 15 to **10 minutes**, and the Horizon budget it shares with `keel-holders` and `keel-trades` has to be checked before that, on the box |
| c | both | | | reports both, promises b |

Why b: it is what NFR-1 means ("behind the latest ledger"), it is what a reader means by a signal
being 15 minutes old, and a under the name "staleness" would repeat handoff item 18, a number
called staleness that measures something else. The case against b: it touches the scanner and
the shared Horizon budget during Week 3, and if the budget does not allow 10 minutes, b cannot be
promised at all. **Answering b commits Al to measuring that budget first.**

Neither clock is the market's: a book that changes between two readings is seen only at the next
one, and no cadence closes that.

**B2. How delivery is shown.** Every entry and event carries `ledgerClosedAt`, `computedAt` and
`publishedAt`, so the lag is read off the item, not asserted. The Week 4 evidence is a log of
every transition in the sprint window with its three times. If none occurs in the window, the
SOW's fallback is a replay from recorded history; Claude recommends running the replay as well
in any case, because seventeen transitions a day make the fallback a test anyone can rerun.

## C. The Atom feed

| # | Question | Claude recommends | Alternative |
|---|---|---|---|
| C1 | Format | **Atom 1.0 only**, at `GET /v1/feed.atom`. Atom has a required stable `id` and `updated` per entry; RSS 2.0 has neither as a requirement | both Atom and RSS 2.0, two serialisations of one list |
| C2 | Scope | one feed of all monitored assets, filtered by `?asset=` and `?kind=` (A3) | one feed per asset at a path of its own |
| C3 | Window | the newest **200 entries** or **7 days**, whichever is fewer | a longer window, which makes every poll heavier |
| C4 | Entry id | a `tag:` URI from the series key, the ledger and the kind, so one transition has one id forever and a reader never sees it twice | a database id, which a restore renumbers |
| C5 | Entry content | the asset, the band before and after, the two bracketing ledgers and times, the flags of the later reading, the three times of B2, and a link to `/asset/{id}/history` | prose only |

## D. The SSE stream

| # | Question | Claude recommends | Alternative |
|---|---|---|---|
| D1 | Path | `GET /v1/stream`, same filters as the feed | a path per asset |
| D2 | Events | `transition`, `collapse_entry`, `collapse_exit`, each with the C5 payload as JSON, plus a comment heartbeat **every 30 seconds** | no heartbeat, which nginx cuts after 65 seconds |
| D3 | Resume | `id:` is the C4 id; on reconnect `Last-Event-ID` replays what the client missed, up to the C3 window | no resume: a dropped connection loses events |
| D4 | Source of events | the API process polls the store every **15 seconds** for readings newer than the last it saw and fans them out to every open stream. It reads the store only (`internal/api/CLAUDE.md` rule 1) | one database query per open stream, which multiplies load by the number of listeners |
| D5 | Limits | at most **5 open streams per IP** and **500 in total**; past that, 429 | none |
| D6 | nginx | `proxy_buffering off` and a longer `proxy_read_timeout` on `/v1/stream` only, in `nginx-keel.conf`, applied by Al | the app sends `X-Accel-Buffering: no` and relies on the heartbeat alone |

## E. Collapse entries and exits

The DEC-030 rule decides when an exit qualifies, so `collapse_entry` and `collapse_exit` need the
marker code, which waits for both collapse fixtures to be verified and moved. **Until then the
feed and stream can ship with `transition` only**, and the other two kinds are added when the
marker code lands, with no change to the URLs or the entry shape.

| | A (Claude recommends) | B |
|---|---|---|
| Order | ship `transition` in Week 3, add the collapse kinds when the markers land | hold the feed until the markers land |
| Why | Week 3's "feed and stream live" does not then depend on the fixture verification | one release, later |

## F. Rate limits and errors (Week 4, decided now because D5 and D6 touch them)

| # | Question | Claude recommends | Alternative |
|---|---|---|---|
| F1 | Where the request limit lives | **nginx `limit_req`**, per IP, for every `/v1/` path, answering 429 with the contract's error body; a separate stream connection cap in the app (D5) | in the Go app for every path |
| F2 | The rate | 60 requests a minute per IP, burst 30 | stricter, which a dashboard that loads several endpoints at once can trip |
| F3 | The Cloudflare User-Agent rule | **allow** the API hostname through for every User-Agent, or at least for `/v1/feed.atom` and `/v1/stream`. A feed that needs no registration but refuses a common client is not open | leave it, and document which clients are refused |

## G. keel-mcp

| # | Question | Claude recommends | Alternative |
|---|---|---|---|
| G1 | The scoped npm name | keep **`@keel-official/mcp`**, which exists, already published, and which users may have installed; the GitHub organisation moving does not require the package to | `@keel-risk/mcp`, a new package, with a deprecation notice on the old one |
| G2 | The three new tools | **`get_exposures`** (Deliverable 1, exists on `feat/get-exposures`), **`get_collapse_events`** (Deliverable 2, `/history`'s `collapseEvents`, after the markers land), **`get_band_transitions`** (Deliverable 3, the feed's entries as JSON). The SOW asks for tools that return "Deliverable 1 and Deliverable 2 figures", and the third returns Deliverable 3's; it counts towards "at least three new tools" only if Al reads the target that way | a third tool on Deliverable 1 or 2 instead, such as `get_asset_exposure` (one asset's `/exposures` row), which meets the SOW's wording without that reading |
| G3 | "Byte for byte" | each tool returns the API's response body unchanged, as text, with no reformatting, so the recorded session can be compared with `curl` output by checksum | a tool that summarises, which cannot meet the target |
| G4 | The version | `0.3.0` for this sprint's tools; `0.2.0` exists only in `package.json` and was never published, so it is skipped rather than reused | publish `0.2.0` as it stands first |
| G5 | `mcpName` | stays `io.github.Keel-Official/keel-mcp` unless the MCP registry entry moves; changing it is a registry action and Al's | change it with the repository |

## H. The contract

Every new path and schema is a change under DEC-003: `/v1/feed.atom`, `/v1/stream`, and the
transition payload schema, as **1.15.0**, a minor, with examples and regenerated mocks. Claude
drafts it after the answers; it is Al's to accept, like 1.14.0 (DEC-003 section 17).

## I. What only Al can do

| # | What | Why it is Al's |
|---|---|---|
| I1 | Answer A to G | the definitions and the promises are Al's |
| I2 | If B1 = b: measure the Horizon budget on the box at a 10 minute scan, before the cadence changes | the host is Al's |
| I3 | F3: the Cloudflare rule | the Cloudflare account is Al's |
| I4 | D6 and F1: apply the nginx changes | `scripts/deploy/` is GREEN to prepare and RED to apply |
| I5 | G1, G4: publish to npm | the npm account is Al's |
| I6 | Record the agent session for G3 | it is evidence of Al's deliverable, made with Al's agent |

## J. Answer in this form

```
A1: A | B
A2: DEC | DEC-003
A3: A | B
B1: a | b | c
C1: Atom only | both
C2 to C5: take the recommendations | list the ones to change
D1 to D6: take the recommendations | list the ones to change
E: A | B
F1 to F3: take the recommendations | list the ones to change
G1: @keel-official/mcp | @keel-risk/mcp
G2 to G5: take the recommendations | list the ones to change
```

## K. The answers, 3 December 2026

Al, in discussion on 3 December 2026: "ambil semua rekomendasi" (take every recommendation).
Written out:

```
A1: A    a transition is two consecutive readings of one series whose bands differ; horizon only
A2: DEC  A1, A3 and B1 go into DEC-031, and the code waits for it
A3: A    one feed and one stream, every kind, filtered by ?asset= and ?kind=
B1: b    the 900 seconds run from the ledger close of the reading to publication
C1: Atom only, at /v1/feed.atom
C2 to C5: the recommendations (one feed, 200 entries or 7 days, tag: ids, the C5 payload)
D1 to D6: the recommendations (/v1/stream, 30 s heartbeat, Last-Event-ID resume,
          a 15 s store poll fanned out, 5 streams per IP and 500 in total, nginx changes)
E: A     ship `transition` in Week 3; add the collapse kinds when the markers land
F1 to F3: the recommendations (nginx limit_req, 60 a minute burst 30, allow every User-Agent)
G1: @keel-official/mcp
G2 to G5: the recommendations (get_exposures, get_collapse_events, get_band_transitions;
          the API body verbatim; 0.3.0; mcpName unchanged)
```

**What B1 = b commits Al to, stated because it was a condition of the recommendation.** The scan
moves from 15 to 10 minutes only after Al measures, on the box, that the Horizon budget shared
by `keel-scan`, `keel-holders` and `keel-trades` allows it (I2). Until then the target is not met
at worst, and the evidence will say so rather than measure the easier clock.

**G2, read as answered.** Taking the recommendation reads the SOW's "at least three new keel-mcp
tools" as counting `get_band_transitions`, a Deliverable 3 figure, beside the two that return
Deliverable 1 and 2 figures. If a reviewer reads the target more narrowly, `get_asset_exposure`
is the fallback named in G2.

## L. Correction to B1, 3 December 2026, after the answers

Added the same day, before any code. Sections B1 and K are kept as written. **Claude's B1 table
was wrong about option b, and Al answered on it.**

**What was wrong.** The row for b said it does not hold today and needs the scan at 10 minutes.
It confused two clocks. Under b the delay runs from the ledger close **of the reading that shows
the change** to publication. A scan reads a book at ledger L and stores the reading seconds
later, so that delay is `computedAt − ledgerClosedAt` plus the API's poll, not the scan interval.
Measured on the local store over the last seven days, `computedAt − ledgerClosedAt` on `horizon`
readings: **median 6.2 s, 95th percentile 9.3 s, maximum 6,381 s**. Production answered
`x-keel-staleness-seconds: 3` on 2 December. So b holds today, with no change to the scan, by a
margin of about 880 seconds.

**What the 15 to 18 minutes was.** The time from a change **in the market** to the next reading
that sees it: up to one scan interval plus a round. Section B1 already said no clock sees the
market. That quantity is NFR-1's ("behind the latest ledger", the age of the newest reading at
any moment), and it is a different promise from delivering a transition once it is observed.

**What changes.**

| Item | Before this correction | After |
|---|---|---|
| B1 | b, as answered | **b, unchanged.** The decision stands; only its stated cost was wrong |
| I2 | Al measures the Horizon budget before the scan moves to 10 minutes | **no longer a condition of Deliverable 3.** It becomes a separate, optional question about NFR-1 (section M) |
| K, the paragraph on B1 | "until then the target is not met at worst" | superseded by this section: the target is met today unless the scanner stalls between reading a book and storing it |

**What b can still fail on, and the evidence must show it.** The 6,381 s maximum above is a reading
stored about an hour and three quarters after its ledger closed, the local scanner stalling mid
round, most likely the laptop sleeping. A transition carried by such a reading would be delivered
late, and the Week 4 log of every transition with its three times (B2) is what shows it, rather
than an average.

## M. Open after the correction: NFR-1 itself

Not a Deliverable 3 question, and not answered by K. NFR-1 asks that live metrics be at most
15 minutes behind the latest ledger. With `keel-scan -interval 15m` and a round of about
3 minutes, the newest reading of the last asset in a round can be about 18 minutes behind just
before the next round ends. Whether to move the scan to 10 minutes for NFR-1, after measuring the
shared Horizon budget on the box, is Al's, and nothing in Deliverable 3 waits for it.
