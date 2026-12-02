# DEC-031: A band transition is a change between two readings of one series, and it is delivered within 900 seconds of its reading's ledger

**Status:** **ACCEPTED** by Al, 2026-12-03, with the four drafted readings of section 4 as
written. Drafted by Claude; the decision is Al's.
**Date drafted:** 2026-12-03
**Date accepted:** 2026-12-03
**Kind:** Methodology definition, recorded. It defines what Keel publishes as a band transition
and which clock the Deliverable 3 delivery target is measured on. It changes no flag, no
threshold, no band and no collapse rule.
**Drafted by:** Claude
**Decided by:** Al, 2026-12-03, in discussion: "ambil semua rekomendasi" (take every
recommendation) of `docs/funding/sow-2-d3-week3-01-distribution-decision-sheet.md`, written out in
its section K and corrected in its section L the same day.
**Zone:** `docs/decisions/` (YELLOW). Claude drafts and amends a record here and must not create
or reverse a decision. The definition will be written into `docs/methodology/` only once this
record is ACCEPTED (DEC-026 section 2.3).
**Number:** DEC-031, the next number after DEC-030, checked free in the working tree on
2026-12-03.
**Relates to:** SOW 2 Deliverable 3, DEC-030 points 1 and 9, `09-flags-and-bands.md` section 5,
NFR-1 (`docs/context/Keel_PRD.md`), DEC-003 (the contract change that carries the feed).
**Supersedes / reverses:** nothing.

---

## 1. The decision

**Al, 2026-12-03. The points below are taken.** The letter after each point is the sheet item it
answers.

1. **A band transition** is two consecutive stored readings of **one series**, in the sense of
   DEC-030 point 1 (one asset, one `data_source`, one `methodology_version`, ordered by ledger),
   whose bands differ. It is dated by the pair: the earlier reading and the later one, each with
   its ledger and close time, as a DEC-030 point 5 bracket. (A1)
2. **Only `horizon` series are published.** Reconstructions (`offers-implied`,
   `trades-implied`) are history, not news. (A1)
3. **Every transition is published, and so is every collapse entry and exit** under DEC-030
   points 2 to 4, as DEC-030 point 9 already says. One feed and one stream carry all of them; a
   consumer narrows them by asset and by kind. No transition is suppressed as noise. (A3)
4. **The delivery target is 900 seconds from the ledger close of the later reading of the
   transition to its publication.** Not from the moment the reading was stored, and not from the
   change in the market. (B1, as corrected in the sheet's section L)

## 2. Why

- **One series, as DEC-030 (point 1).** A band that changes because the methodology changed is not
  a market event, and the feed and the timeline must not disagree about which changes are real.
- **Horizon only (point 2).** An `offers-implied` reading of February 2026 published in December
  would read as news.
- **Everything, filtered by the consumer (point 3).** BTC changed band 71 times in the seven days
  to 2 December 2026, almost all CRITICAL to HIGH and back (sheet section 1). Suppressing that is a
  judgement about which warnings matter, which `11-limitations.md` principle 1 does not allow; a
  consumer who wants only collapses asks for `kind=collapse_entry,collapse_exit`.
- **The ledger clock (point 4).** It is what NFR-1 and a reader mean by a signal being fresh: how
  far behind the chain it is. Measured from storage, the number would hide a scanner that read a
  book and stored it an hour later; measured from the market, no reading can know when the market
  changed.

## 3. Alternatives rejected

| Item | Rejected | Why |
|---|---|---|
| A1 | transitions across series | a methodology change reads as a market event |
| A1 | every data source | reconstructions are not news |
| A3 | a separate feed of collapse events | two URLs that can drift apart |
| B1 | a: from storage to publication | hides a scanner that stalls between reading and storing |
| B1 | from the change in the market | no reading sees it; it is NFR-1's question (sheet section M), not delivery's |

## 4. What the drafting had to fill in, for Al to check

The answers did not settle the items below. Each is stated as the drafting reads it, so that
accepting this record accepts them too, or Al marks them otherwise.

1. **What "publication" is, when the API cannot write.** `keel serve` reads the store and never
   writes to it (`internal/api/CLAUDE.md` rule 1), so it cannot store a publication time that
   survives a restart. The drafting reads publication as **the moment the API first emits the
   transition**: the stream event carries `emittedAt`, the time it was sent. Every feed entry and
   event also carries the later reading's `ledgerClosedAt` and `computedAt`. The delivery evidence
   is then a stream client's log: for every transition in the sprint window, `emittedAt − ledgerClosedAt`,
   with its three times. The feed, polled, shows only that the entry is there, not when it
   appeared.
2. **The bound the API adds.** The API polls the store every 15 seconds (sheet D4), so it adds at
   most about 15 seconds after `computedAt`, plus the time to write the event. On 2 December 2026
   `computedAt − ledgerClosedAt` was a median of 6.2 s on the local store over seven days, and the
   one production response read for it, `/v1/exposures`, reported 3 s (sheet section L), so the target has about 880 seconds of margin when the scanner is healthy,
   and none when it stalls.
3. **"Observed during the sprint".** A transition whose later reading's ledger closed between
   2026-11-21T00:00:00Z and 2026-12-18T23:59:59Z, the sprint's four weeks (decision sheet of
   Deliverable 1, section G3). The stream did not exist before Week 3, so transitions from before
   it went live were never delivered live. The drafting reads the SOW's replay clause as covering
   them: they are delivered by replay from recorded history, and the evidence says which were live
   and which were replayed. **This is the item most worth Al's attention**, because it decides
   whether "every band transition observed during the sprint" can be met at all.
4. **Where the definition is written.** In `docs/methodology/13-collapse-timeline.md` as a new
   section, because DEC-030 point 9 makes the feed the timeline's other face and the series is the
   same. Writing it moves the document set to `1.5.0-draft` under DEC-014 section 10, as `13` moved
   it to `1.4.0-draft`. A file of its own is the alternative; the version moves either way.

## 5. Consequences

- **For `docs/methodology/`:** the section of item 4.4, drafted by Claude once this record is
  ACCEPTED, citing it.
- **For the contract, under DEC-003:** `GET /v1/feed.atom` and `GET /v1/stream`, the transition
  payload, as 1.15.0 (sheet section H), drafted for Al to accept.
- **For the code:** the `transition` kind can be built once this record and the contract are
  accepted. The collapse kinds wait for the DEC-030 marker code, which waits for both collapse
  fixtures (sheet section E).
- **For the scan:** nothing. NFR-1 is a separate question (sheet section M).

## 6. Not decided by this record

1. The feed's and stream's shape, limits and paths: the sheet's sections C, D and F, answered, and
   carried by the contract rather than by a methodology record.
2. keel-mcp: the sheet's section G.
3. NFR-1 and the scan cadence (sheet section M).

## 7. Amendment history

This record is append-only from its first commit. An amendment adds a row here and text below the
section it concerns, and no earlier sentence is edited or deleted.

| Date | Amendment |
| --- | --- |
| 2026-12-03 | Drafted, PROPOSED |
| 2026-12-03 | Accepted by Al ("accept DEC-031"), section 4 included as drafted |
