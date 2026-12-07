# An agent session against https://api.keels.app/v1

Recorded 2026-12-07T20:05:26.495Z to 2026-12-07T20:06:01.308Z. Host `claude -p` (Claude Code 2.1.311), model `claude-opus-5-5`, 4 turns. MCP server `npx -y @keel-official/mcp@0.3.0`. Result: **PASS**.

The question is `prompt.txt`. The model could call Keel tools only, and chose these:

| # | Tool | Arguments | API body | Member | Match | Tool SHA-256 | API SHA-256 |
|---|---|---|---|---|---|---|---|
| 1 | get_exposures | `{}` | 3 | exposures (the whole body) | yes | `a305e8d117f64bee` | `a305e8d117f64bee` |
| 2 | get_collapse_events | `{"assetId":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 1 | collapseEvents | yes | `ca25a927d8f665e9` | `ca25a927d8f665e9` |
| 2 | get_collapse_events | `{"assetId":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 1 | collapseRule | yes | `b8e9cbb20bf26bbd` | `b8e9cbb20bf26bbd` |
| 3 | get_band_transitions | `{"asset":"USTRY:GCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC"}` | 2 | events (26 tool, 26 feed) | yes | `ac5ec45d349d21c4` | `ac5ec45d349d21c4` |

Ledger sequences named in the answer: 37; found verbatim in the API bodies: 37.

API bodies (`api/NN.body`, verbatim):

| # | Path | Status | Methodology | Bytes | SHA-256 |
|---|---|---|---|---|---|
| 1 | `/asset/USTRY%3AGCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC/history?resolution=day&limit=2000` | 200 | 1.0.8-draft | 1157541 | `f5fc18005ef4e8403b984e4f18ab8fbfa2f95249da5ff5061141f96c65387aff` |
| 2 | `/feed.atom?asset=USTRY%3AGCRYUGD5NVARGXT56XEZI5CIFCQETYHAPQQTHO2O3IQZTHDH4LATMYWC` | 200 | 1.0.8-draft | 46640 | `083e85b51861b203617d2d5d54c8cb00d3f02cd403622fa55e492871685c765f` |
| 3 | `/exposures` | 200 | 1.0.8-draft | 26102 | `c0394c5b96a4570f9fa6872229fb1f900fd1765b332803ef84078413fa82e890` |

## The answer, as the model gave it

Methodology version for all figures: **1.0.8-draft**. Keel's thresholds are chosen, not calibrated against past incidents. This is a reading of liquidity, not a credit decision.

## 1. Blend v2 reserves compared with Keel's max safe collateral

The ratio is exposure ÷ max safe collateral (`ratioA`), rounded up. Above 1 means the pools hold more than Keel's limit.

**EXCEEDS (over the limit)**
| Asset | Keel ledger | Exposure (USDC) | Max safe (USDC) | Ratio | Binding limit |
|---|---|---|---|---|---|
| XLM | 65877001 | 85,986,619 | 74,424 | **1155.36** | Liquidation only (manipulation is unreachable) |
| USDGLO:GBBS…S6XV | 65877000 | 671.64 | 33.95 | **19.78** | Liquidation only (manipulation is unreachable) |
| EURC:GDHU…NPP2 | 65876992 | 74,142.72 | 19,681.48 | **3.77** | Manipulation |
| USDx:GAVH…KDMN | 65877000 | 794.46 | 0.000003978 | **199,713,536** | Manipulation (max safe is near zero) |

**WITHIN (under the limit)**
| Asset | Keel ledger | Exposure (USDC) | Max safe (USDC) | Ratio | Binding limit |
|---|---|---|---|---|---|
| USTRY:GCRY…MYWC | 65877000 | 626.41 | 68,575.57 | **0.009135** | Manipulation |
| AQUA:GBNZ…AQUA | 65876990 | 305.08 | 3,043.78 | **0.100230** | Manipulation |

Caveats:
- The pool balances were read at ledgers 65875942–65875947. That is about 1,045–1,059 ledgers before Keel's readings above (roughly 1.5 hours).
- Supplied amounts are an upper bound.
- Path payments and centralised exchange liquidity are not counted, so the ratios may overstate the risk.
- USDC is the quote asset, so it gets no verdict.
- 10 reserves are not monitored by Keel. Their exposure is null, which means unknown, not safe.

## 2. USTRY collapse events

The window covered is ledgers 65518119–65877000 (Horizon readings). USTRY collapsed (band CRITICAL) **7 times**, and **none is still ongoing**. Each event is a bracket: it started after the first ledger and by the second.

| # | Entry (after → at) | Exit (after → at) | Exit confirmed at |
|---|---|---|---|
| 1 | 65622518 → 65622698 (Nov 23) | 65622698 → 65622878 | 65623598 |
| 2 | 65757686 → 65757866 (Nov 30) | 65770465 → 65770645 (Dec 1) | 65771365 |
| 3 | 65791042 → 65791222 (Dec 2) | 65791222 → 65791402 | 65792122 |
| 4 | 65806746 → 65806926 (Dec 3) | 65806926 → 65807106 | 65807826 |
| 5 | 65827624 → 65827803 (Dec 4) | 65827984 → 65828163 | 65828884 |
| 6 | 65837834 → 65838014 (Dec 5) | 65838014 → 65838194 | 65838914 |
| 7 | 65860082 → 65860260 (Dec 6) | 65860260 → 65860427 | 65861123 |

Event 2 is the only long one, at about 18 hours. All the others lasted about one or two 15-minute readings.

## 3. Band changes in the public feed

The feed covers the last 7 days and was last updated 2026-12-06T21:28:31Z. It has 26 USTRY entries: 14 band changes, 6 collapse entries and 6 collapse exits. Event 1 (Nov 23) is older than 7 days, so it is not in the feed. Every band change goes between HIGH and CRITICAL.

The latest five band changes, newest first:
1. **65860260 → 65860427** (Dec 6, 20:28Z): CRITICAL → HIGH
2. **65860082 → 65860260** (Dec 6, 20:13Z): HIGH → CRITICAL
3. **65838014 → 65838194** (Dec 5, 13:25Z): CRITICAL → HIGH
4. **65837834 → 65838014** (Dec 5, 13:10Z): HIGH → CRITICAL
5. **65827984 → 65828163** (Dec 4, 23:29Z): CRITICAL → HIGH

Every move to CRITICAL comes with the same flags: MANIPULATION_CHEAP, MANIPULATION_RATIO_LOW and THIN_DEPTH_5PCT, plus the two holder-concentration flags (HOLDER_CONCENTRATION_EXTREME and HOLDER_CONCENTRATION_HIGH). When the band returns to HIGH, only the holder-concentration flags remain. So USTRY's order book repeatedly gets thin enough for its price to be cheap to manipulate, then recovers.

The last band the feed published is HIGH. I did not take a fresh risk reading, so I haven't confirmed the band at the current ledger.
