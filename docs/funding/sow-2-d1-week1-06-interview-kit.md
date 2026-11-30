# SOW 2, Week 1, Part 6: interview kit for the customer development conversations

**Status:** DRAFT. Claude wrote it; Al reviews, edits and runs the conversations.
**Date:** 24 November 2026
**Source:** the Keel Customer Development Plan of 3 November 2026 (`Docs/Keel Customer Development V1.docx`):
its target segments (section 3), four hypotheses (section 4) and activities (section 5). This kit adds
no hypothesis and changes none. **No person is named here and nobody has been contacted.** Who to
approach, and every message sent, is Al's.

## 1. What the plan commits to

| Commitment (plan section 5) | Count | Evidence it counts |
|---|---|---|
| Conversations with Stellar builders across the four segments, each with a short walkthrough | 6 to 8 | notes per conversation |
| A first user from an Indonesia Ambassador Program project | 1 (partner to be confirmed) | commit or pull request |
| One observed keel-mcp session with an AI agent builder, tool calls logged | 1 | the log |
| Users by the end of the period | at least 3 | see 2 |

**A user counts only** if the team integrates the Keel API or keel-mcp into its code (link to the commit
or pull request), or uses a Keel figure in a documented decision and confirms it in writing. A dashboard
visit counts for nothing. If fewer than 3 are reached, the report states the actual number.

## 2. Rules for every conversation

1. **Ask before showing.** Hypothesis 1 is that builders do not check depth today. Showing Keel first
   contaminates that answer.
2. **One shared reference:** the February 2026 YieldBlox event, where one trade on a near-empty USTRY/USDC
   market moved the price about 100 times. Use it as a frame, not as a pitch.
3. **A rejected hypothesis is recorded as invalidated, not reworded** (plan section 4.1).
4. A builder integrating counts for more than a builder saying it is useful. Record what they do, not what
   they say they would do.
5. Say what Keel is not: a liquidity reading, not a credit or investment decision, read-only, and it
   publishes no price feed.

## 3. The segments and who fits

| Segment (plan 3.1) | Fits a builder who | Not in scope this month |
|---|---|---|
| Ambassador Program projects | is in the ambassador network and can ship within the period | |
| Lending-adjacent apps | builds leverage tools, liquidation keepers, or yield routers on Blend | large lending protocols |
| Price-consuming apps | reads Reflector or another oracle price (prediction markets, payment apps) | |
| AI agent builders | has an agent acting on Stellar DeFi through MCP | |

## 4. Question guide (30 minutes)

Order matters. Part A is asked **before** any demonstration.

**A. Today (hypothesis 1), 10 minutes**
1. What does your application do with a price? What decision does it make from it?
2. Where does that price come from? Who else could move it?
3. Before it acts, does it read anything besides the price itself? Order book depth, pool reserves,
   volume, holder concentration?
4. Has it ever acted on a price you later did not trust? What happened?
5. If you wanted to check the market behind a price today, what would you build or use?

**B. The reference (frame), 3 minutes**
6. You may know the February YieldBlox event. In your own words, what would have had to be true in your app
   for it to survive that?

**C. Walkthrough, 8 minutes** (show one asset the builder actually uses)
7. Dashboard: the band, the depth at the three price bands, and the `maxSafeCollateral` figure.
8. API: one call and its provenance block (ledger sequence, methodology version).
9. keel-mcp: one tool call from an agent.
10. Which of the three would you actually use, and why? (hypothesis 2)

**D. What they would do with it (hypothesis 3), 6 minutes**
11. Would it be a check before acting (warn or refuse when the band is `CRITICAL`), or something you look at?
12. What would make you not trust it? What is missing?
13. For a lending-adjacent builder only: if you could see how much of an asset is supplied across Blend pools
    next to its safe collateral capacity, what would you do with that? *(This tests the Lending Exposure
    Map idea. Do not show draft numbers.)*

**E. Close, 3 minutes**
14. Would you try it in your code this month? What is the smallest first step? Can I help you reach a first
    working request?
15. May I record your answer in writing and link to it?

## 5. The observed keel-mcp session (hypothesis 4)

For one AI agent builder. Ask them to run **their own agent** on a task it already does (lend, borrow or
swap on Stellar), with keel-mcp connected, and to think aloud.

Record: the task given; every tool call and its arguments; what the agent did with each response; whether
it refused, warned or ignored; anything the builder said was missing. Save the log as evidence. Do not
steer the agent. Ask for consent to keep the transcript.

## 6. The evidence log (fill one row per conversation)

| # | Date | Who (role, project) | Segment | H1 checks depth today? | H2 surface chosen | H3 check or display | H4 (agent only) | Integrated? link | Written confirmation? | Notes file |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | | | | | | | | | | |
| 2 | | | | | | | | | | |
| 3 | | | | | | | | | | |
| 4 | | | | | | | | | | |
| 5 | | | | | | | | | | |
| 6 | | | | | | | | | | |

**Scoring a hypothesis:** note for each conversation `supported`, `rejected` or `no evidence`, with the
sentence or the commit that shows it. Do not average. Report counts.

## 7. A first message to a builder (edit freely, then send yourself)

> Hi [name]. I am working on Keel, a public read-only tool that measures how much can be traded at a Stellar
> asset's price before the price breaks, from SDEX order books and AMM reserves. Every figure carries the
> ledger and methodology version it came from. I am speaking with a few builders whose apps act on Stellar
> prices, to learn what they check today. It takes 30 minutes, and I would ask before I show anything. Would
> you have time this week or next? Nothing to prepare.

## 8. What this kit cannot do

It cannot choose people, send a message, or record what anyone said. The Week 1 output "first interviews
scheduled" is met only when a conversation has a date, which only Al can arrange. The plan names the
Ambassador Chapter Lead as the route to the Indonesia partner; Al decides how to use it.
