# DEC-026: Claude may draft in `docs/methodology/`, and unverified fixtures go to `testdata/fixtures-draft/`

**Status:** **ACCEPTED by Al, 2026-11-24: option A of section 2.1, with the rule of
section 2.3, and a review on 20 December 2026 (section 7).** In force from the commit
that carries the section 3 rows in `CLAUDE.md` (section 7 item 5).
Drafted by Claude at the owner's request. The status line of the first commit is kept
verbatim in section 7.
**Date drafted:** 2026-11-24
**Kind:** Zone change. It loosens one row (`docs/methodology/`) and adds one row
(`testdata/fixtures-draft/`). It changes no formula, no threshold and no `.claude/` rule.
**Depends on:** `CLAUDE.md` working zones table; DEC-025 section 4 item 1 (the definition
that needs writing); DEC-008 (the precedent for a recorded reclassification).
**Zone:** `docs/decisions/` (YELLOW).

---

## 1. Why this record exists

DEC-025 is accepted and its section 4 item 1 says the definition is written in
`docs/methodology/`. That directory was RED ("Al writes the definitions"). On
24 November 2026 its row and the `testdata/fixtures/` row were removed from `CLAUDE.md`
without a replacement row or a record. That leaves two paths with no owner, which the map
calls a bug, and it is a loosening made without a record, which the map says is Al's to
make on purpose. This record supplies the missing half.

## 2. The decision to make (owner's)

### 2.1 `docs/methodology/`

| Option | Meaning | Cost |
| --- | --- | --- |
| **A. YELLOW (recommended)** | Claude may write here. After each change Claude explains each design decision in three sentences and names one rejected alternative. Al ratifies by commit. | The paid deliverable can now contain words Al did not choose. Mitigated by the rule in 2.3 |
| B. RED with a standing exception | Stays RED. Claude may draft only text that transcribes an ACCEPTED DEC (here DEC-025), nothing else | Needs a rule that says what "transcribes" means, and that boundary is arguable file by file |

Recommendation: A, with 2.3. Reason: B reads as a lock but depends on judging
"transcription" case by case, and the repository has been defeated by that kind of
judgment-based lock before.

### 2.2 `testdata/fixtures-draft/`

New row, **YELLOW**: Claude may write hand-computation drafts here with every calculation
step shown. Nothing here is a fixture. Nothing in `internal/` may read it. A file leaves
this directory only when Al has verified every number and moves it to
`testdata/fixtures/` himself. `testdata/fixtures/` stays RED and stays in the deny list.

Stated assumption: numbers Claude drafts are not independent of Claude's reading of the
rule. The draft is a worked example for Al to check, not an oracle. The independence
guarantee of `testdata/fixtures/` is kept only because the move is Al's act, after
recomputing each figure himself.

### 2.3 Rule that goes with option A

What a methodology text MEANS stays Al's. Claude may add a definition only where an
ACCEPTED DEC states its content, and cites that DEC beside it. Where a DEC leaves a choice
open, Claude states the options and one recommendation and leaves the text marked
`[OWNER TO CHOOSE]`. This is the same split `docs/report/` already uses.

## 3. Patch for `CLAUDE.md` (Al applies it; Claude does not loosen its own brief)

Add these rows to the working zones table, then correct the `docs/context/` row, which
still says "`docs/methodology/` is red":

```
| `docs/methodology/` | YELLOW | the paid deliverable. Claude may write a definition only where an ACCEPTED DEC states its content, citing it (DEC-026 section 2.3); an open choice is left as [OWNER TO CHOOSE]. Al ratifies by commit |
| `testdata/fixtures-draft/` | YELLOW | UNVERIFIED hand-computation drafts, every step shown. Not fixtures, never read by code. Al verifies each number and moves the file to `testdata/fixtures/` himself |
```

In the `docs/context/` row, change "`docs/methodology/` is red and deliberately NOT
enforced, because the map gives Claude a job inside it" to say it is YELLOW and not
enforced.

## 4. What this does not change

`testdata/fixtures/`, `testdata/manual/` and `docs/context/` stay RED and enforced.
`internal/domain/compute.go` stays under DEC-008 and the ordering rule: no function is
written before its expected values are verified in `testdata/fixtures/`. The drafts in
`testdata/fixtures-draft/` do not satisfy that rule.

## 5. Checks to update

P2-9 will pass once the two rows exist. Whether a probe should assert that
`testdata/fixtures-draft/` is not imported from Go code is open; it would be a tightening,
so Claude can add it after acceptance.

## 6. Amendment history

This record is append-only from its first commit.

| Date | Amendment |
| --- | --- |
| 24 November 2026 | Accepted |
| 24 November 2026 | Section 7 added: the option taken, the review point, and the status line of the first commit. Header status rewritten to name the option, because the edited line read "ACCEPTED ... Not in force until the owner accepts it" |
| 24 November 2026 | Section 3 applied to `CLAUDE.md` by Al, with rows for `internal/blend` and `docs/funding/`; the `docs/context/` sentence corrected by Claude on Al's instruction. Section 7 item 5 and the header updated. In force from the commit that carries the rows |

## 7. Acceptance, 24 November 2026

**Al, 24 November 2026. Option A of section 2.1 is taken, with the rule of section 2.3,
and section 2.2 as written.** The row "Accepted" in section 6 said that much without naming
the option. This section names it, because "accepted" without saying to what is the failure
DEC-016 and DEC-018 recorded.

1. `docs/methodology/` is YELLOW under the rule of section 2.3.
2. `testdata/fixtures-draft/` is YELLOW as section 2.2 states it.
3. **Review on 20 December 2026**, the end of SOW 2 counted from 21 November 2026, when the
   work began. The rows stay in force until Al decides otherwise: the review is a decision
   to make, not an expiry. A loosening made for one sprint should not become permanent only
   because nobody looked at it again.
4. **The reason recorded.** Option B depends on judging "transcription" sentence by sentence
   (section 2.1), and SOW 2 is one builder over thirty days. That option A also matches what
   had already happened, `12` having been drafted before this record was in force, is noted
   here and is not the reason.
5. **Section 3 applied by Al, 24 November 2026**, with two further rows that P2-9 reported as
   unowned: `internal/blend` and `docs/funding/`. The `docs/context/` sentence that still
   called `docs/methodology/` red was corrected by Claude on Al's explicit instruction. The
   allow rules for `testdata/fixtures-draft/**` in `.claude/settings.json` are committed with
   the rows. The probe of
   section 5 is `P2-29` in `scripts/audit-verification.sh`, added by Claude the same day as
   a tightening.

The status line of this record's first commit, verbatim:

> **Status:** **PROPOSED, 2026-11-24. Not in force until the owner accepts it and applies
> section 3 to `CLAUDE.md`.** Drafted by Claude at the owner's request. Claude does not
> create or reverse a decision, so every choice below is marked as the owner's to make.
