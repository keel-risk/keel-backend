# DEC-029: A draft fixture may be verified by two separate evaluators and the owner's review

**Status:** **ACCEPTED, 2026-11-28. IN FORCE since the owner applied section 5 to
`CLAUDE.md` on 2026-11-28.** It was PROPOSED until the owner accepted it, and it was not in
force between acceptance and the patch. Drafted by Claude at the owner's request. The choice in section 2
is the owner's, stated in discussion on 28 November 2026; this record writes it down and
names what it costs. Claude does not create or reverse a decision.
**Date drafted:** 2026-11-28
**Kind:** Process. It changes how a file in `testdata/fixtures-draft/` is verified before Al
moves it to `testdata/fixtures/`. It changes no formula, no threshold, no verdict row, no
zone and no `.claude/` rule.
**Amends:** DEC-026 section 2.2 (the sentence "A file leaves this directory only when Al has
verified every number") and section 4 (the drafts "do not satisfy that rule"). DEC-026's text
is not edited; this record is read together with it, and a row is added to its section 6.
**Does not amend:** the ordering rule (DEC-008, held in `CLAUDE.md`). A function is still
written only after its expected values are in `testdata/fixtures/`. This record changes how
those values are verified, not when the function may be written.
**Number:** DEC-029, the next number after DEC-028, checked free in `docs/decisions/` on
2026-11-28.
**Zone:** `docs/decisions/` (YELLOW).

---

## 1. Why this record exists

DEC-026 section 2.2 lets Claude draft hand-computation fixtures, and keeps their independence
by one act: Al recomputes every figure himself before moving the file. For the exposure
comparison draft (`exposure-comparison-draft.md`, 29 cases) that act costs on the order of
170 field-level decisions. On 28 November 2026 the owner found that this cost blocks the
critical path of SOW 2 Week 1 and D1 (the endpoint and the dashboard wait on it), and asked
for verification to be automated, with the owner reviewing and revising.

Two facts frame the choice:

1. The arithmetic was never the risk. An exact-arithmetic script reproduces it. What a
   fixture guards against is a **misreading of the rule**, which a single reader cannot catch
   in its own output.
2. Automating with one evaluator written by the same reader who wrote the draft produces a
   check that always agrees with the draft. That is program output, not an oracle.

## 2. The decision to make (owner's)

| Option | Meaning | What it still catches |
| --- | --- | --- |
| A. Owner recomputes every figure (DEC-026 as written) | Unchanged | Arithmetic and misreadings, independently of Claude |
| **B. Two evaluators and owner review (owner's choice, 28 November 2026)** | Evaluator A is written by the Claude session that wrote the draft. Evaluator B is written by a separate Claude session that sees only the methodology files and the case inputs, never the draft or evaluator A. Each emits every field of every case with a one-sentence reason citing `12` or `08`. A tool compares A, B and the draft field by field. Al reviews every difference and a sample of agreeing traces, decides each difference from the methodology text, and moves the file himself | Arithmetic; misreadings where the two readers differ; internal inconsistency of the draft |
| C. One evaluator and owner review | As B without evaluator B | Arithmetic only, in practice |

Recommendation: B. Reason: it is the cheapest form that keeps a second reading. C is rejected
because one reader agrees with itself.

## 3. What option B costs, stated so that it is not forgotten

- **The two readers are the same model.** A misreading both sessions share is not caught.
  Hand recomputation by Al did not have this weakness. This is the accepted cost.
- **Clean-room is by instruction, not enforcement.** Evaluator B's session is told which
  files it may read; nothing in the container prevents it from reading others. Its report
  states what it read.
- **Agreement is not proof.** A field on which A, B and the draft agree is still reviewed by
  sample, not assumed right.

## 4. Rules that go with option B

1. A fixture verified this way carries in its header: `Verified under DEC-029: evaluators A
   and B, owner review by Al on <date>`, the commit or file hash of both evaluators, and the
   number of differences found and how each was resolved.
2. A difference is resolved only from the text of `docs/methodology/` and the DECs it cites.
   **Never by changing the methodology text to fit a number**, and never by choosing the
   value two of the three sources share without reading the rule.
3. Where the methodology does not decide a field (for the exposure draft: caveat 2 when
   `C_max` is absent, cases 3, 5b and 8e), the fixture marks it as undetermined, or Al
   decides it in a DEC first. A tool never fills it.
4. Neither evaluator lives in `internal/`, and nothing in `internal/` imports either. They
   are review tools, not implementations. The domain function is still written from the
   methodology, after the fixture moves.
5. The move to `testdata/fixtures/` stays Al's act. `testdata/fixtures/` stays RED and
   in the deny list.
6. The rule that fixture numbers are never changed to match code is unchanged.

## 5. Patch for `CLAUDE.md` (Al applies it; Claude does not loosen its own brief)

In the `testdata/fixtures-draft/` row, replace "Al verifies each number and moves the file
to `testdata/fixtures/` himself" with:

```
Al verifies each number, or verifies it under DEC-029 (two evaluators and owner review), and moves the file to `testdata/fixtures/` himself
```

No other row changes.

## 6. Review

Reviewed together with DEC-026 on 20 December 2026 (DEC-026 section 7 item 3): whether
option B caught what option A would have, judged from the differences it reported.

## 7. Amendment history

This record is append-only from its first commit.

| Date | Amendment |
| --- | --- |
| 28 November 2026 | Drafted as PROPOSED |
| 28 November 2026 | Accepted by the owner. In force once the `CLAUDE.md` patch of section 5 was applied, which the owner did on the same day. The status line is corrected to say so; sections 1 to 6 are unchanged |
