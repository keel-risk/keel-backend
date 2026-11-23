# Blend v2 pools: which oracles they use, and what can be read about each

**Date:** 24 November 2026
**Zone:** `docs/evidences/` (YELLOW). Every contract address is written in full below or
is the first eight characters of one that is.
**Read at or before ledger 65634568**, the latest ledger the RPC reported just after the
last of these reads. The Stellar CLI printed no ledger in a verbose run, so no per read
ledger exists; the configuration read here changes only when an admin changes it.
**For:** SOW 2, Deliverable 1, Week 1: "classify oracle source per reserve (SDEX,
external feed, or NAV)".
**This file classifies nothing.** It records what the contracts say about themselves. The
mapping from oracle to class is not decided (section 5).

## 1. The 12 pools and the oracle each is configured with

From `get_config` on each pool, by the `stellar` CLI 27.1.0 against
`https://mainnet.sorobanrpc.com`, read only.

| Pool | Status | Oracle | Family (section 2) |
|---|---|---|---|
| `CAJJZSGM...` | on-ice | `CCVTVW2CVA7JLH4ROQGP3CU4T3EXVCK66AZGSM4MUQPXAI4QHCZPOATS` | A |
| `CAIYBZSB...` | setup | `CCVTVW2CVA7JLH4ROQGP3CU4T3EXVCK66AZGSM4MUQPXAI4QHCZPOATS` | A |
| `CCCCIQSD...` (YieldBlox) | on-ice | `CD74A3C54EKUVEGUC6WNTUPOTHB624WFKXN3IYTFJGX3EHXDXHCYMXXR` | A |
| `CBNR7PYF...` | setup | `CDWVDWLUO37EGDQASENM7KQS5CM656I5KPQ2CMUBEXVFBQM5XAUDOMTT` | A |
| `CADR6Q2U...` | setup | `CAVRP26CWW6IUEXBRA3Q2T2SHBUVBC2DF43M4E23LEZGW5ZEIB62HALS` | A |
| `CDMAVJPF...` | admin frozen | `CAVRP26CWW6IUEXBRA3Q2T2SHBUVBC2DF43M4E23LEZGW5ZEIB62HALS` | A |
| `CALRF5I2...` | setup | `CCCG2Q67D245Q74D2IJXOLEBJVV4Z26C727G4SSMBSGDJRMQVHJK7XIZ` | A |
| `CAE7QVOM...` | admin frozen | `CAD2MCFUXSNE4NU3G3YQUIWRZYPAUIPN45NHQCEBGJXRGFXU62JQOTUU` | B |
| `CB4OFHAY...` | setup | `CBRSGBE2NV7ACJS7RPMN5LDAFAB2NMDMXCJDJIIZKIWTXCBNZYEMCVE6` | B |
| `CBYOBT7Z...` | frozen | `CDCFT5QDCNRJFRXWTTQJSJPEILIKTH2AYBFBM5HJEXMEVRHT5CEM52D6` | B |
| `CC4HHXPK...` | on-ice | `CBMGLKUQZVSAIL5CPDDAWSUY7MAKXISHMOZEVLMBUWBMFGHRJSR4WYRF` | C |
| `CDZVHCO7...` | admin on-ice | `CC4VF5DWLP7BITBPT4VMXP3SZ3FSTVMHG2B73Q4ZACAL7DMNVUX3EGL4` | D |

Twelve pools, ten distinct oracles. Two oracles are each shared by two pools:
`CCVTVW2C...` (`CAJJZSGM...` and `CAIYBZSB...`) and `CAVRP26C...` (`CADR6Q2U...` and
`CDMAVJPF...`).

## 2. Four families, by the functions each contract exposes

(`stellar contract info interface`.)

- **A, aggregators** (`oracles`, `asset_configs`, `max_age`, `base`, `assets`, `lastprice`,
  `add_oracle`, ...). Seven pools. They wrap other oracles and are readable: see section 3.
- **B, setter only wrappers** (`CAD2MCFU`: `add_asset`, `lastprice`; `CBRSGBE2`:
  `add_asset`, `set_oracles`; `CDCFT5QD`: `set_config`, `set_proxy`). Three pools. The
  interface has a setter for what they wrap and **no getter**, so what they wrap cannot be
  read through it.
- **C, a feed** (`CBMGLKUQ`: `price`, `prices`, `add_feed`, `update_feed`, `set_resolution`).
  `base()` is `{"Other":"USD"}` and `resolution()` is 43200 seconds, so twelve hours.
- **D, a model** (`CC4VF5DW`: `get_pt`, `get_maturity`, `get_future_pt_value`,
  `get_initial_implied_apy`). `get_description()` returns **"Spectra Deterministic Oracle -
  Zero Coupon Bond Model"**.

## 3. Reading through an aggregator

For family A the chain is readable on chain, with no outside table:

`pool.get_config().oracle` then `aggregator.asset_configs()[asset].oracle_index` then
`aggregator.oracles()[index].address`, which is the oracle that actually prices the asset.

| Aggregator | `max_age` (s) | Underlying oracles, by index |
|---|---:|---|
| `CAVRP26C...` | 600 | 0: `CBWUSO5XZICR4FPKAQ4YDIYNZ2T26QMKUHWOSMPMWTXHFP3SJTAXGNCK`; 1: `CAFJZQWSED6YAWZU3GWRTOCNPPCGBN32L7QV43XX5LZLFTK6JLN34DLN` |
| `CCCG2Q67...` | 600 | 0: `CCXUCI36ZMUPHAQENQURA4R6QMXA7F4KYWUGNFLQ7ADJ5YEMPJV7PNPL`; 1: `CAFJZQWS...` |
| `CCVTVW2C...` | 900 | 0: `CAFJZQWS...` |
| `CD74A3C5...` | 900 | 0: `CALI2BYU2JE6WVRUFYTS6MSBNEHGJ35P4AVCZYF3B6QOE3QKOB2PLE6M` |
| `CDWVDWLU...` | 900 | 0: `CALI2BYU...` |

Each underlying oracle, as it describes itself (`base`, `resolution`, `decimals`, `assets`):

| Oracle | `base()` | Resolution | Decimals | Assets |
|---|---|---:|---:|---|
| `CALI2BYU...` | `Stellar` contract `CCW67TSZ...` (the USDC asset contract) | 300 | 14 | 52, all `Stellar` addresses |
| `CAFJZQWS...` | `Other` `USD` | 300 | 14 | 16, all `Other` symbols (BTC, ETH, USDT, ...) |
| `CBWUSO5X...` | `Other` `USD` | 300 | 14 | 3, all `Stellar` addresses: `CBLV4ATS...` (USTRY), `CAL6ER2T...`, `CD6M4R23...` |
| `CCXUCI36...` | `Other` `USD` | 300 | 14 | the same three |

**A worked example, the YieldBlox pool the 22 February incident happened in.** Its oracle
`CD74A3C5...` lists 7 assets. For USTRY (`CBLV4ATS...`) `asset_configs()` gives
`oracle_index` 0 and `max_dev` 10, so USTRY is priced by `CALI2BYU...`, whose base is the USDC
contract. `CALI2BYU...` is the oracle
`docs/evidences/2026-08-31-ustry-reserve-config-history.md` section 0 names as "Reflector,
wrapped by the adapter".

**Two oddities, recorded here and followed up in section 7.** `assets()` of `CD74A3C5...` lists 7 assets
while `asset_configs()` returned 5; the two absent are `CB226ZOE...` (USDGLO) and
`CCCRWH6Q...` (PYUSD). And `CBWUSO5X...` and `CCXUCI36...` list the same three `Stellar`
assets priced in USD; each sits at index 0 of a different aggregator (`CAVRP26C...` and
`CCCG2Q67...`), and both of those aggregators put `CAFJZQWS...` at index 1.

## 4. What this does not establish

- **What a family or an oracle IS.** `CALI2BYU...` pricing 52 assets against the USDC
  contract is consistent with a DEX derived feed, and the earlier evidence file calls it
  Reflector, but this file read nothing that says how its prices are produced.
- **The provenance of `CBWUSO5X...`, `CCXUCI36...`, `CBMGLKUQ...` and `CAFJZQWS...`.** Their
  `base` and asset lists are read; who runs them and from what data is not.
- **Anything about family B.** The interface gives no getter.
- **A price.** No `lastprice` was read, so nothing here says what any oracle reports.

## 5. What is not decided

The SOW names three classes: SDEX, external feed, NAV. Two things read here do not sit
obviously in any of the three: a **deterministic zero coupon bond model** (family D) and a
**twelve hour feed** (family C). Whether to widen the classes, to fold them into one of the
three, or to report them as unclassified is a methodology decision, and so is who maintains
the table from oracle address to class.

The SOW's budget has a "Stellar lending and Soroban data review" line that covers
"oracle source classification", so a reviewer is already planned for exactly this table.

## 6. Reproduce

```
stellar contract invoke --id <pool> --send=no --rpc-url https://mainnet.sorobanrpc.com \
  --network-passphrase "Public Global Stellar Network ; September 2015" \
  --source-account GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7 -- get_config
```

and the same with `oracles`, `asset_configs`, `base`, `resolution`, `decimals`, `assets`,
`max_age` or `get_description` on the oracle. `stellar contract info interface --id <oracle>`
lists what a contract exposes. The source account is public and never signs.

## 7. The resolver's output (added later the same day)

`internal/blend/oracle.go` follows the chain of section 3 for every reserve. Run
`keel blend -oracles -no-discover`; it reads, prints and stores nothing, and classifies
nothing. Resolution reads were made at ledgers **65634686 to 65634691**.

### 7.1 Result for the 53 reserves of the 12 pools

| Status | Reserves | Meaning |
|---|---:|---|
| `resolved` | 31 | the oracle that prices the reserve is known |
| `not-aggregator` | 17 | the pool's oracle has no `oracles()`: pools `CAE7QVOM...`, `CB4OFHAY...`, `CBYOBT7Z...`, `CC4HHXPK...`, `CDZVHCO7...` (family B, C, D) |
| `base-asset` | 2 | the reserve is the aggregator's base asset (USDC, in `CBNR7PYF...` and `CCCCIQSD...`), which has no `asset_configs()` entry by construction |
| `asset-not-configured` | 3 | the aggregator lists the asset in `assets()` or the pool holds it, but `asset_configs()` has no entry: `CB226ZOE...` (USDGLO) in `CBNR7PYF...` and `CCCCIQSD...`, and `CCCRWH6Q...` (PYUSD) in `CCCCIQSD...` |

The 17 and the 3 are the places where no oracle can be named. Why the YieldBlox adapter
lists USDGLO and PYUSD in `assets()` and has no configuration for them was not read, and
whether the pool can price those reserves was not tested.

### 7.2 Which oracle serves the 31 resolved reserves, and what it is asked

| Underlying oracle | Reserves | Asked for the reserve as | Quotes against |
|---|---:|---|---|
| `CAFJZQWS...` | 12 | a **symbol**: `Other:XLM`, `Other:USDC`, `Other:EURC` | `Other:USD` |
| `CALI2BYU...` | 10 | the **asset contract address** (`Stellar:C...`) | the USDC asset contract |
| `CBWUSO5X...` | 6 | the asset contract address | `Other:USD` |
| `CCXUCI36...` | 3 | the asset contract address | `Other:USD` |

### 7.3 A finding the first reading missed: the same asset is priced differently by pool

Each `asset_configs()` entry has a key, the asset as the pool names it, and an `asset`
field, the asset **as the underlying oracle is asked for it**. They differ.

- In the aggregator of the Fixed pool, `CCVTVW2C...`, the asset contract of XLM
  (`CAS3J7GY...`) is asked of `CAFJZQWS...` as **`Other:XLM`** (`max_dev` 60), USDC as
  `Other:USDC` (20) and EURC as `Other:EURC` (20).
- In the YieldBlox adapter, `CD74A3C5...`, the same XLM asset contract is asked of
  `CALI2BYU...` as **itself**, `Stellar:CAS3J7GY...` (`max_dev` 0).

So one asset is priced from a symbol on one feed in one pool and from a contract address on
another feed in the next. All three symbols are present in `CAFJZQWS...`'s list of 16
(`BTC, ETH, USDT, XRP, SOL, USDC, ADA, AVAX, DOT, MATIC, LINK, DAI, ATOM, XLM, UNI, EURC`),
and its other 13 are `Other` symbols too. `max_dev` takes the values 0, 1, 5, 10, 20 and 60
across the aggregators; **what it measures and in what unit was not read**.

### 7.4 What the resolver does not do

It follows one level. An underlying oracle that is itself an aggregator is not followed
further, and none was met. It does not say how any of these prices are produced, which is
what classification needs, and it does not read a price.
