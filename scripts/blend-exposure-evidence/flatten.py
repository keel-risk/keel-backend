#!/usr/bin/env python3
"""Flatten a saved GET /v1/exposures response into one CSV row per (asset, pool).

    python3 -I scripts/blend-exposure-evidence/flatten.py <exposures.json> <out.csv>

It COPIES values and does NO arithmetic: every cell is a string from the response, so the
CSV can be checked against the JSON by eye. Asset-level columns repeat on each pool row.
Rows are sorted by (coverage, asset contract, pool) so two runs diff cleanly (NFR-9).
"""
import csv, json, sys

COLS = [
    "coverage", "asset_code", "asset_issuer", "asset_contract", "pool", "pool_ledger",
    "pool_supplied", "pool_exposure_usdc", "asset_supplied_total", "asset_exposure_usdc",
    "keel_ledger", "ledger_gap", "mid_price", "max_safe_collateral",
    "sell_depth_at_liquidation_delta", "verdict", "binding_term", "ratio_a", "ratio_liq",
    "ratio_man", "manipulation_state", "caveats",
]


def s(v):
    return "" if v is None else str(v)


body = json.load(open(sys.argv[1]))
rows = []
for it in body["items"]:
    a = it.get("asset") or {}
    for p in it.get("pools") or []:
        rows.append({
            "coverage": it["coverage"],
            "asset_code": s(a.get("code")),
            "asset_issuer": s(a.get("issuer")),
            "asset_contract": it["contractAddress"],
            "pool": p["poolAddress"],
            "pool_ledger": s(p.get("poolLedgerSeq")),
            "pool_supplied": s(p.get("suppliedUnits")),
            "pool_exposure_usdc": s(p.get("exposureUsdc")),
            "asset_supplied_total": s(it.get("suppliedUnits")),
            "asset_exposure_usdc": s(it.get("exposureUsdc")),
            "keel_ledger": s(it.get("keelLedgerSeq")),
            "ledger_gap": s(it.get("ledgerGap")),
            "mid_price": s(it.get("midPrice")),
            "max_safe_collateral": s(it.get("maxSafeCollateral")),
            "sell_depth_at_liquidation_delta": s(it.get("sellDepthAtLiquidationDelta")),
            "verdict": s(it.get("verdict")),
            "binding_term": s(it.get("bindingTerm")),
            "ratio_a": s(it.get("ratioA")),
            "ratio_liq": s(it.get("ratioLiq")),
            "ratio_man": s(it.get("ratioMan")),
            "manipulation_state": s(it.get("manipulationState")),
            "caveats": ";".join(c["code"] for c in it.get("caveats") or []),
        })
rows.sort(key=lambda r: (r["coverage"], r["asset_contract"], r["pool"]))
with open(sys.argv[2], "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=COLS)
    w.writeheader()
    w.writerows(rows)
print(f"{len(rows)} row(s)")
