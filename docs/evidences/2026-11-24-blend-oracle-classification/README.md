# Blend v2 reserves: price source class, draft table and evidence package

**Date:** 24 November 2026 (reads on 23 November 2026, 19:25Z to 19:50Z)
**Zone:** `docs/evidences/` (YELLOW). It was first written to `docs/evidence/` (singular), a path the zone map does not name, and was moved here on 24 November 2026 so that the existing row covers it. Keel read only: nothing here writes to `docs/methodology/`
and no resolver was implemented or changed.
**For:** SOW 2, Deliverable 1, Week 1: "classify oracle source per reserve (SDEX, external
feed, or NAV)".
**Status:** APPROVED by Al, 30 November 2026, as the Week 1 classification (section 5, Sheet D5). Claude produced the table; the taxonomy choices in section 5 are Al's.
Builds on `../2026-11-24-blend-oracle-landscape/README.md` (which classified nothing).
**Read at RPC ledgers 65635162 to 65635257** (`https://mainnet.sorobanrpc.com`, Stellar CLI
27.1.0 and `@stellar/stellar-sdk` simulate calls, nothing signed). Each line of `raw/*.ndjson`
carries its own ledger. Resolver reads: `raw/resolver-output.txt`, ledgers 65635162 onward.

**Two source files cited below are not stored in the repository**, because their upstream licences do not clearly allow copying them in. `raw/spectra-oracle-lib.rs` is from `perspectivefi/spectra-oracles-stellar-public` (Business Source License 1.1), HEAD `05f4cd8`, sha256 `9b8fc717b007812bf5658b2301acca731cfe34ed81173f55453e38f0bcf951d0`. `raw/orbit-bridge-oracle-contract.rs` is from `zenith-protocols/orbit-contracts` (no licence file), HEAD `1d02ab3`, sha256 `01afaeba5cfdf5a080cf6ff00ea9c00d91d01c3b8de531313f62fcf4a2e98eda`. To re-check a statement that rests on them, fetch the file at that commit and compare the hash. `raw/blend-oracle-aggregator-contract.rs` (MIT) is stored. The licence call is the owner's to confirm.

## 1. Result

All 53 reserves of the 12 pools have a class or a reason code
(`classification-table.csv`, key `(pool, reserve)` to `(final oracle, key asked)`, plus the
columns `price_unit` and `usd_comparable`, because oracles do not quote the same unit):

| Class or code | Reserves | Final oracles |
|---|---:|---|
| `sdex` | 16 | `CALI2BYU` (10 through aggregators, 6 through two bridge wrappers) |
| `external_feed` | 20 | `CAFJZQWS` (13), `CBMGLKUQ` (4), `CB5OTV4G` (3) |
| `nav` (proposed) | 10 | `CBWUSO5X` (6), `CCXUCI36` (3, stale), `CC4VF5DW` (1) |
| `fixed_peg` (approved, D1) | 7 | none: price is a constant 1.0; split into three kinds in section 4 |

**The six final oracles you named are not the complete set.** Resolving the three wrappers
found two more leaves: `CBKGPWGK` (Reflector fiat rates, also the FX leg of Etherfuse) and
`CB5OTV4G` (FxDAO). Only `CB5OTV4G` is the final oracle of any reserve (3). `CBKGPWGK`
is the FX leg of Etherfuse and is the final oracle of none. 7 reserves reach no oracle at
all (section 4).

Pool status for context: no pool is active (landscape section 1). The 7 `fixed_peg` reserves
sit in pools that are `setup` (`CBNR7PYF`, `CB4OFHAY`), `admin frozen` (`CAE7QVOM`) or
`on-ice` (`CCCCIQSD`, the one holding material supply).

## 2. Evidence package, one block per final oracle

"Official list" means a provider-published address list. Where none was found it says so.
The one external list used is the Stellar developer docs page
[oracle-providers](https://developers.stellar.org/docs/data/oracles/oracle-providers),
source file
[`oracle-providers.mdx` at commit 5231aec](https://github.com/stellar/stellar-docs/blob/5231aec14780bb8e1504f3162bf4f80d38ab90ea/docs/data/oracles/oracle-providers.mdx)
(last changed 2026-11-20), saved as `raw/stellar-docs-oracle-providers.mdx`. It is a
third party list of what providers told Stellar, not the providers' own site: the
Reflector docs site renders client side and could not be read by `curl`.

| | `CALI2BYU` | `CAFJZQWS` | `CBWUSO5X` | `CCXUCI36` | `CBMGLKUQ` | `CC4VF5DW` |
|---|---|---|---|---|---|---|
| Full address | `CALI2BYU2JE6WVRUFYTS6MSBNEHGJ35P4AVCZYF3B6QOE3QKOB2PLE6M` | `CAFJZQWSED6YAWZU3GWRTOCNPPCGBN32L7QV43XX5LZLFTK6JLN34DLN` | `CBWUSO5XZICR4FPKAQ4YDIYNZ2T26QMKUHWOSMPMWTXHFP3SJTAXGNCK` | `CCXUCI36ZMUPHAQENQURA4R6QMXA7F4KYWUGNFLQ7ADJ5YEMPJV7PNPL` | `CBMGLKUQZVSAIL5CPDDAWSUY7MAKXISHMOZEVLMBUWBMFGHRJSR4WYRF` | `CC4VF5DWLP7BITBPT4VMXP3SZ3FSTVMHG2B73Q4ZACAL7DMNVUX3EGL4` |
| Interface | SEP-40 (`lastprice`, `price`, `prices`, `base`, `assets`, `last_timestamp`, `set_price`) | same Reflector interface | SEP-40 plus `set_price(updates, timestamp)`, `twap`, `x_*`, `config` | same WASM `52ec506f` as `CBWUSO5X` | SEP-40 plus `add_feed`, `update_feed`, `set_resolution` | `lastprice(asset)` ignoring the asset, `get_pt`, `get_maturity`, `get_future_pt_value`, `get_initial_implied_apy` |
| Price basis (`base()`) | `Stellar` `CCW67TSZ...` (the USDC contract) | `Other:USD` | `Other:USD` | `Other:USD` | `Other:USD` | none; price of one PT in its underlying, not USD |
| `decimals()` | 14 | 14 | 14 | 14 | 8 | 18 |
| `resolution()` | 300 s | 300 s | 300 s | 300 s | 43200 s | none |
| Observed update cadence | 12 consecutive gaps of exactly 300 s, newest 2026-11-23T19:25:00Z | same, 12 gaps of 300 s | 11 gaps of 300 s per asset, newest 19:25:00Z | **no price returned**; `last_timestamp` 1764017100 = 2025-11-24T20:45:00Z, 364 days old | SolvBTC, xSolvBTC: 10 to 30 s; USDC: 302 to 310 s; PYUSD: 50 s to 23140 s (6.4 h) in 10 records spanning 19.6 h | computed at read time, timestamp = ledger time; no pushes |
| Official list match | **Yes**, "Stellar Mainnet DEX", Reflector, Mainnet | **Yes**, "External CEXs & DEXs", Reflector, Mainnet | **No** list entry. Only a label "Etherfuse Oracle", domain etherfuse.com, in [stellar-expert/public-directory](https://github.com/stellar-expert/public-directory/blob/f6e63b1561ae26ae8a911b058cc1e46013870ec0/accounts/CBWUSO5XZICR4FPKAQ4YDIYNZ2T26QMKUHWOSMPMWTXHFP3SJTAXGNCK.json) | **No** list entry, same WASM as `CBWUSO5X`, same admin | **Yes**, "SEP-40 price oracle (supported Stellar assets)", RedStone, Mainnet; contract meta `source_repo: redstone-finance/redstone-public-contracts` | **No** list entry. Source found at [perspectivefi/spectra-oracles-stellar-public](https://github.com/perspectivefi/spectra-oracles-stellar-public) (HEAD 05f4cd8, 2026-10-23), and the deployed WASM `4a444181...` was compared with a rebuild (section 2.3): same source and SDK, **not byte identical** |
| Admin or owner | not read | not read | `GDH3FRHO...` | `GDH3FRHO...` (same) | owner `GCXYXZHR...` | owner `CCUMB5LL...` |

Sources for the class: `CALI2BYU`, a Reflector oracle on the SDEX (also
[`int_reflector_prices__sdex`](https://github.com/stellar/stellar-dbt-public/blob/a5ae897605d6f3ec875090811e2a07babb524806/models/docs/intermediate/reflector_prices/int_reflector_prices__sdex.md)
in Stellar's public dbt project, which names the same address). How Reflector derives the
price from trades (window, weighting, venues) was **not read**.

**The class of `CAFJZQWS` rests on the label only.** "External CEXs & DEXs" is Reflector's
own description. Nothing on chain says where its prices come from.

### 2.1 Etherfuse, `CBWUSO5X` (and the dead `CCXUCI36`)

Instance storage (`raw/instance-storage.txt`, ledger 65635185): `admin`, `base_asset`
`Other:USD`, `decimals` 14, `fx_oracle_address` **`CBKGPWGK...`** (Reflector fiat rates),
`fxs` USD, MXN, BRL, `max_yield_deviation` 5 (`CCXUCI36`: 1), `period` 86400000 ms,
`resolution` 300000 ms. It exposes `set_price(updates: Vec<i128>, timestamp)`: an admin
pushes a vector of prices with no asset keys. So the price is **pushed by one admin key**, in
the asset's own currency, converted to USD with Reflector's FX leg. USTRY reads 1.0813 USD
(`CBWUSO5X`, 19:25Z), CETES 0.0622, TESOURO 0.2156. Etherfuse describes its stablebonds as
valued at NAV and redeemable at NAV (web search, third party summary; the oracle's own
documentation was **not found**). Proposed class `nav`, provenance `directory_only`.

`CCXUCI36` has the same code and the same admin, `lastprice` returns nothing for all three of
its assets, and its last write was 364 days ago. It is the final oracle of 3 reserves in
`CALRF5I2` (setup, supply 0). `max_age` 600 on its aggregator means the pool cannot read it.

### 2.2 RedStone, `CBMGLKUQ`

`CC4HHXPK` (on-ice) uses it directly, not through an aggregator. It is asked for
`Stellar:<asset contract>` (SolvBTC, xSolvBTC, USDC, PYUSD). The Stellar docs describe RedStone as a **push model**:
off-chain relayers write signed multi-source aggregated prices "whenever a feed moves beyond
its deviation threshold (0.01% to 0.5%), or at least once per heartbeat (typically 12 or 24
hours)". On chain `resolution()` is 43200 s, which matches the 12 hour heartbeat. Observed:
PYUSD updated 50 s apart at one end and 6.4 h apart at the other, so the heartbeat is a
**maximum gap, not a cadence**. Class `external_feed`, attribute `heartbeat_s=43200`.
`prices()` returned at most 10 records, so the 19.6 h window is all that was observed.

### 2.3 Spectra, `CC4VF5DW` (pool `CDZVHCO7`, reserve `CCXU7Z4F`)

Source read (`raw/spectra-oracle-lib.rs`): the contract header says
`price = FV / (1 + APY)^t`; `lastprice` ignores its asset argument; there is **no
cross-contract call** anywhere in the file (0 matches for `invoke_contract`, `Client::`).
The inputs are in instance storage: `apy` 70000000000000000 (7% at 18 decimals), `future_pt`
1e18, `maturity` 1793577609 (2026-11-02T00:00:09Z), `start_t` 1781094215 (2026-06-10),
`pt` `CCXU7Z4F...` (symbol `wPT-steakUSDC(USDC)-2026/11/02`). No oracle address is stored.
`set_future_pt_value` is owner only. At ledger 65635200 `lastprice` is 1e18 at ledger time:
the bond **has matured**, so the price is now simply the owner's `future_pt_value`.

Answer to "where does the underlying price come from": **it does not come from anywhere.** The
price is a closed form of parameters an owner set. Proposed class `nav`, not `derived`.

**The price is in units of the underlying, not USD.** `lastprice` returns 1e18 at 18
decimals, which is 1.0 *steakUSDC*, and the oracle has no USD leg. Compared with a USD value
(any of the other 52 rows) the number is wrong by whatever steakUSDC is worth in USD. The
table says so in two columns: `price_unit` = "underlying of the PT (steakUSDC), NOT USD" and
`usd_comparable` = `no`. **Matured:** `maturity` is 2026-11-02T00:00:09Z, 21 days before the
read, so `lastprice` is now the constant `future_pt_value` (the code returns it directly once
`now >= maturity`) and no longer a time decaying price. Attribute
`matured=2026-11-02;price_is_future_pt_value_constant`.

**Deployed WASM against a rebuild** (`raw/spectra-wasm-comparison.txt`,
`scripts/blend-oracle-classification/compare-wasm-sections.py`):

- The deployed hash `4a4441814cc6beb69692b0d11fe7bf83761146d0ab98a6f06750c2f4c37a12cd` is the
  one in the contract instance and equals the SHA-256 of the fetched WASM (29909 bytes).
- **HEAD is not what is deployed.** Its `Cargo.lock` pins `soroban-sdk` 23.5.3; the deployed
  metadata says 23.5.1, and so does the initial public commit `2284212` (2026-08-09). The
  deployed contract was built from the lineage of that commit. `contracts/` is **unchanged
  between `2284212` and HEAD**: only `Cargo.toml` and `Cargo.lock` differ, so the source
  read above is the same code.
- Rebuilt at `2284212` with rustc 1.93.1 (the deployed `rsver`), `--locked`, then
  `wasm-opt -Oz --strip-debug --strip-dwarf --strip-producers` (Binaryen 133, the flags of
  the repo's `scripts/build.sh`). Section by section against the deployed file: type, import,
  function, table, memory and export sections, and the **contract spec, contract meta and
  env meta custom sections, are byte identical**. The code section differs in 365 of 15888
  bytes (same length), the global section in 4 of 33, and the data section is 24 bytes
  shorter.
- The differences are explained by embedded build paths: the deployed file carries
  `/home/locallegend/.cargo/registry/...` and a `/home/locallegend/.rustup/toolchains/...`
  standard library path, the rebuild carries the paths of this machine, and string lengths
  shift the addresses the code uses. A second attempt with `--remap-path-prefix` brought the
  file closer (29869 against 29909 bytes) but not to equal, so **a byte for byte
  reproduction was not achieved**, and the Binaryen version used for the deployed file is
  unknown.

Result, stated narrowly: **same source, same SDK and compiler, same interface and metadata;
not proven byte identical.** I did not decompile the code section. The conclusion that the
price has no oracle input rests on the source plus the absence of any stored oracle address.

### 2.4 FxDAO, `CB5OTV4G` (reached only through the proxy `CDCFT5QD`)

Not one of your six. `assets()` is `Other:USD`, `Other:EUR`, `Other:GBP`, `base()` is
`Stellar:CAS3J7GY...` (XLM), 7 decimals, 300 s. Instance storage `CoreData`: `adm`
`GCOMGAD2...`, which is **the same key as the proxy's `ADM_KEY`**. Its `lastprice` takes a
`caller` and the proxy's route is `oracle_type: Paid`. Called with the proxy as caller,
`lastprice` fails with `Error(Contract, #2)` and `quota(proxy)` returns `null`. So these 3
reserves (USDx, EURx, GBPx in `CBYOBT7Z`, frozen) are **unreadable now**. I did not decode
error 2; "no quota" is an inference from `quota` being null. Class `external_feed` (an operator
pushes fiat rates, `set_records`), provenance `directory_only` (label "FxDAO Oracle",
domain fxdao.io, same public-directory source as above).

### 2.5 `CBKGPWGK`, Reflector fiat rates (not a reserve oracle, but on three paths)

Official list: "Fiat exchange rates", Reflector, Mainnet. `base` `Other:USD`, 14 decimals,
300 s, `last_timestamp` 1795461600. `lastprice(Other:USD)` is exactly 1e14 at every record.

## 3. The three wrappers without getters (task 2)

The interface has no getter, but the instance storage is readable by `getLedgerEntries`
(`scripts/blend-oracle-classification/inst.mjs`). No WASM decompiler is installed here; where the source exists it
answered the question without one.

| Wrapper | Pool | Instance storage | Source |
|---|---|---|---|
| `CAD2MCFUXSNE4NU3G3YQUIWRZYPAUIPN45NHQCEBGJXRGFXU62JQOTUU` | `CAE7QVOM` (admin frozen) | `StellarOracle` = `CALI2BYU...`, `OtherOracle` = `CBKGPWGK...`, `ADMIN` `GDILTRFI...`, WASM `a71a844e` | `source_repo: github:zenith-protocols/orbit-contracts`, `bridge-oracle/src/contract.rs` |
| `CBRSGBE2NV7ACJS7RPMN5LDAFAB2NMDMXCJDJIIZKIWTXCBNZYEMCVE6` | `CB4OFHAY` (setup) | same two addresses, `ADMIN` `GBIWJGAO...`, WASM `b88a19b0` | none in meta; **behavior only**, see below |
| `CDCFT5QDCNRJFRXWTTQJSJPEILIKTH2AYBFBM5HJEXMEVRHT5CEM52D6` | `CBYOBT7Z` (frozen) | `CONFIG` (base `Other:XLM`, base oracle `CB5OTV4G`, 7 decimals), one route per asset: XLM to `CAFJZQWS` as `Other:XLM` (`Free`), USDx/EURx/GBPx to `CB5OTV4G` as `Other:USD`/`EUR`/`GBP` (`Paid`) | none in meta, **not read** |

**The bridge wrapper, from source** (`raw/orbit-bridge-oracle-contract.rs`, repo HEAD
`1d02ab3`, 2026-01-23): `lastprice(asset)` looks up `BRIDGE(asset)`. If the target is a
`Stellar` asset it calls `StellarOracle.lastprice`. If it is `Other:USD` it returns
**a hardcoded 1.0 (1e14) stamped with the ledger time**, calling no oracle at all. Any
other `Other` symbol goes to `OtherOracle`. The routes were read from persistent storage
(`scripts/blend-oracle-classification/bridge.mjs`): in `CAD2MCFU` only `BRIDGE(CBZPEXQL...)` (oUSD) exists, mapped to
`Other:USD`. In `CBRSGBE2` only `BRIDGE(CBKGPWGK...)` exists, mapped to `Other:USD`. Every
other asset is unbridged and goes to `StellarOracle`, confirmed by the two wrappers returning
**byte identical price and timestamp** to `CALI2BYU` for XLM, USTRY and CETES
(`raw/jobs2.ndjson`, ledgers 65635197 to 65635199). `CBRSGBE2` matches that behavior on
every asset tested but its code was **not read**, so its class rests on observed equality.

**An anomaly in `CB4OFHAY`:** its 4th reserve is `CBKGPWGK...`, which is the Reflector
fiat oracle contract itself, not a token (it has no `symbol`). The pool config has
`c_factor` 0, `l_factor` 1e7 and supply 0, the same shape as the oUSD reserve of `CAE7QVOM`.
I could not tell whether it is a configuration mistake. It is in the table as a constant 1.0.

## 4. The constant 1.0 finding, split into three kinds (7 reserves)

The first draft treated the 7 as one case. They are three mechanisms that make different
claims, so `peg_basis` in the table keeps them apart. All 7 are class `fixed_peg` (D1,
approved).

**What the aggregator does** (`raw/blend-oracle-aggregator-contract.rs`,
`blend-capital/oracle-aggregator` HEAD `b97e0a8`, 2025-04-11; the YieldBlox fork
`yieldblox/oracle-aggregator` HEAD `2307a9b`, 2025-04-16, has an identical `contract.rs`
ignoring whitespace). `lastprice(asset)` returns `10^decimals` stamped with the **ledger
time** if the asset is in `base_assets` or equals `base`, and only otherwise looks up
`asset_configs`. `assets()` is `base_assets` plus the keys of `asset_configs`, which is why
the landscape file saw assets listed in `assets()` with no config. `add_base_asset` is admin
only, with the comment that it "should be used sparingly and only for assets that are
redeemable for the base asset, and no safe oracle exists".

| `peg_basis` | Reserves | Mechanism | Claim it makes |
|---|---:|---|---|
| `base_identity` | 2 | USDC is the aggregator's `Base` in `CBNR7PYF` and `CCCCIQSD` | price of the base asset in itself, true by definition |
| `admin_declared_base_asset` | 3 | USDGLO in both pools, PYUSD in `CCCCIQSD`, each listed in the on chain `BaseAssets` entry (read at ledger 65635375) | an admin (`GBCAS7XI...`) declared the asset redeemable 1:1 for USDC and **no oracle checks it** |
| `admin_declared_usd_bridge` | 2 | bridge wrapper `BRIDGE(asset)` = `Other:USD`: oUSD in `CAE7QVOM`, and the oracle contract reserve in `CB4OFHAY` | a bridge admin routed the asset to a hardcoded USD 1.0 |

The units differ: the first two kinds are 1.0 **USDC** (the aggregator's base), the bridge
is 1.0 **USD**. The middle kind is the one that matters for the 22 February incident:
`CCCCIQSD` is the YieldBlox pool, and PYUSD and USDGLO there are priced at exactly 1.0 with
a fresh timestamp, whatever they trade at, by an admin's declaration. The observed prices
(`raw/jobs4.ndjson`, ledgers 65635242 and 65635243) are `10000000` at 7 decimals for USDC,
USDGLO and PYUSD.

**The deployed code was not rebuilt.** `CDWVDWLU...` and `CCVTVW2C...` share WASM
`41df0489` and carry `source_repo: blend-capital/oracle-aggregator`; `CD74A3C5...` has WASM
`8cf43882` and `source_repo: yieldblox/oracle-aggregator`. The on chain `BaseAssets`
entries and the observed prices agree with the source, which is consistent with it but is
not a proof.

**Not settled by this split.** Whether `base_identity` belongs in `fixed_peg` at all: an
asset priced against itself makes no peg claim. It is kept so one rule covers the 53 rows,
and the column lets you move it. The `CB4OFHAY` row is flagged
`reserve_asset_is_not_a_token`: the reserve address is the Reflector fiat oracle contract,
which has no `symbol`, so the pool config looks like a mistake and the row says nothing
about a real asset.

## 5. Decisions

Al's answers (24 November 2026), recorded here because they shape the table:

- **D1, approved:** class `fixed_peg`, after splitting the 7 reserves first. Done in section 4.
- **D2, approved:** heartbeat, stale, via_wrapper, unreadable_now and provenance are
  attributes (column `attributes`), never classes.
- **D3, approved:** a final oracle with no provider list entry is classified, with a
  provenance attribute. Spectra needed two more steps, both done: the deployed WASM was
  compared with a rebuild (section 2.3), and the unit of its price and its maturity are
  marked (`price_unit`, `usd_comparable`, `matured`).

**Still open, for Al:**

1. Does `base_identity` (USDC priced against USDC, 2 reserves) belong in `fixed_peg`?
   **Recommendation: yes, keep it, so one rule covers every constant 1.0**, and let
   `peg_basis` carry the difference. A reviewer who disagrees can filter on the column.
2. The `CB4OFHAY` reserve whose asset is an oracle contract. **Recommendation: leave it
   `fixed_peg` with the flag** and ask the pool's operator whether it is intended. The pool
   is in `setup` with zero supply, so the row changes no exposure figure.
3. The table mixes units (`price_unit`): 16 `sdex` rows and the 5 USDC pegs are in USDC,
   31 rows are in USD, 1 row is in the PT's underlying. **Recommendation: the table keeps
   each oracle's own unit and a later comparison step converts**, so the table stays a
   record of what each oracle says and not of Keel's reading of it.

**Answered, 29 November 2026.** The three items above, and the rest of what the table
needed, were put to Al as D1 to D6 of `docs/funding/sow-2-d1-week1-05-decision-sheet.md`
(section D). That numbering is the sheet's and is not the D1 to D3 at the top of this
section. Al's answers, recorded in full in the sheet's section G2:

- **Sheet D1 (item 1 above):** yes, `base_identity` is `fixed_peg`, and `peg_basis` carries
  the difference.
- **Sheet D2 (item 2 above):** yes, `CB4OFHAY` stays `fixed_peg` with its flag, and the pool
  operator is to be asked.
- **Sheet D3 (item 3 above):** yes, each oracle's own unit is kept and conversion is a later
  step.
- **Sheet D4, the taxonomy:** (a) Spectra is `nav` and RedStone is `external_feed`, as the
  table has them. (b) **The class attaches to the pair (route, asset asked)**: the oracle the
  pool is configured with, followed through `path` to the final oracle, and `key_asked`. Not
  to an oracle alone, because six of the oracles pools call return different classes for
  different assets in this table (`CAVRP26C`: 4 `external_feed`, 6 `nav`; `CCCG2Q67`: 2 and 3;
  `CAD2MCFU`, `CBRSGBE2`, `CDWVDWLU`, `CD74A3C5`: `sdex` beside `fixed_peg`), and the
  `fixed_peg` rows have no final oracle at all. The table already holds one row per reserve
  with its `path`, `final_oracle` and `key_asked`, so no row changes.
- **Sheet D5:** the table is approved as the Week 1 classification, with the 3 FxDAO rows
  (USDx, EURx, GBPx) marked as unsupported. **That marking is not yet in the table:** on
  29 November the three rows still read `external_feed` with the attribute
  `unreadable_now=Error(Contract,#2)` and no `unsupported` mark. Adding it goes through
  `build-table.py`, and until it is done the approval carries that condition open.
  **Done later on 29 November:** `build-table.py` now adds the attribute `unsupported` to
  the three FxDAO routes, and the table was regenerated. Exactly those three rows changed;
  their class stays `external_feed`, because a status is an attribute and never a class
  (D2 above). The XLM row through the same proxy ends at Reflector and is not marked.
- **Sheet D6:** the Spectra and Orbit sources stay out of the repository, cited by commit and
  hash as at the top of this file.

The **Status** line at the top of this file still reads DRAFT and was written on
24 November. It is not edited here; the answer above is what changed it.
**30 November 2026:** Al changed the Status line to APPROVED.

## 6. What is not established

- How Reflector derives `CALI2BYU` and `CAFJZQWS` prices from trades. The class follows the
  providers' own names for the feeds.
- Etherfuse's own statement that its oracle price is NAV. Proposed from the admin push,
  the yield deviation guard, and Etherfuse's NAV redemption claim in third party pages.
- A byte identical rebuild of the Spectra WASM (section 2.3), and the meaning of FxDAO `Error #2`.
- That the deployed aggregators run the code read in section 4: `CDWVDWLU...` and `CCVTVW2C...` share WASM `41df0489` and carry `source_repo: blend-capital/oracle-aggregator`; `CD74A3C5...` has WASM `8cf43882` and `source_repo: yieldblox/oracle-aggregator`. The two repos' `contract.rs` match, but I did not rebuild either WASM.
- Whether `CB4OFHAY`'s oracle-contract reserve is intended.
- Update cadence beyond the last 10 to 13 records per asset (about 1 h for the 300 s feeds).

## 7. What was not done, by your rule

**Still not done: the resolver.** D1 to D3 are approved but the table as a whole is not, so no
resolver changes and no tests. `internal/blend/oracle.go` exists from the earlier
landscape work and still resolves one level and classifies nothing. After you approve the
table and D1 to D3, the work is: resolve at runtime at a recorded ledger, extend resolution
through the three wrappers and the proxy, treat a final oracle absent from the table as
`unknown_leaf` (never a default class), and add tests with `make ci`, `make test` and
`make arch`. I have not run those three, since nothing changed in code.

## 8. Reproduce

The scripts are in `scripts/blend-oracle-classification/` (GREEN). `inv.sh <contract> <fn>
[--arg ...]` is one simulated invoke with the public unsigned source account. `inst.mjs
<contract...>` prints instance storage. `bridge.mjs <wrapper> <asset...>` reads
`BRIDGE(asset)`. `reads.mjs <jobs.json>` reads `lastprice` and `prices` (run where
`@stellar/stellar-sdk` resolves; edit the `createRequire` path). `build-table.py`
regenerates `classification-table.csv` from `raw/reserves53.csv`, run from this directory.
`compare-wasm-sections.py A B` compares two WASM files. The reserve rows come from
`keel blend -oracles -no-discover` run from the repository root.

The Spectra rebuild: check out `2284212` of `perspectivefi/spectra-oracles-stellar-public`,
delete its `rust-toolchain.toml`, use rustc 1.93.1 with
`cargo build --release --target wasm32v1-none -p spectra-oracle --locked`, then
`wasm-opt -Oz --strip-debug --strip-dwarf --strip-producers` (Binaryen 133).
