#!/usr/bin/env python3
"""Build classification-table.csv from the resolver rows and the routes read on chain.

Run from the evidence directory:
  python3 <repo>/scripts/blend-oracle-classification/build-table.py

Inputs: raw/reserves53.csv (resolver output, one row per reserve), raw/asset-symbols.json.
The routing for the three wrappers and the proxy is the one read in README section 3.
A final oracle that is not listed in LEAF is never given a default class.
"""
import collections
import csv
import json

sym = json.load(open("raw/asset-symbols.json"))
ORACLE_CONTRACT_AS_RESERVE = "CBKGPWGK"
sym["CBKGPWGKSKZF52CFHMTRR23TBWTPMRDIYZ4O2P5VS65BMHYH4DXMCJZC"] = "(none: oracle contract, no token interface)"

# leaf prefix -> (name, class, price_unit, usd_comparable, attributes)
LEAF = {
    "CALI2BYU": ("Reflector Stellar Mainnet DEX", "sdex", "USDC (contract CCW67TSZ)", "assumes_usdc_eq_usd", ""),
    "CAFJZQWS": ("Reflector External CEXs & DEXs", "external_feed", "USD", "yes", ""),
    "CBWUSO5X": ("Etherfuse Oracle", "nav", "USD", "yes", "provenance=directory_only;fx_leg=CBKGPWGK"),
    "CCXUCI36": ("Etherfuse Oracle (old instance)", "nav", "USD", "yes",
                 "stale_since=2025-11-24;no_price_returned;provenance=directory_only;fx_leg=CBKGPWGK"),
    "CBMGLKUQ": ("RedStone SEP-40", "external_feed", "USD", "yes", "heartbeat_s=43200"),
    "CC4VF5DW": ("Spectra Deterministic Oracle", "nav", "underlying of the PT (steakUSDC), NOT USD", "no",
                 "admin_parameter;matured=2026-11-02;price_is_future_pt_value_constant;"
                 "source_match=interface_and_metadata_identical_code_not_byte_reproduced"),
    "CB5OTV4G": ("FxDAO Oracle", "external_feed", "USD per proxy route (oracle base() is XLM)", "unresolved",
                 "provenance=directory_only;unreadable_now=Error(Contract,#2);proxy_has_no_quota"),
}
LEAF_ADDR = {
    "CBMGLKUQ": "CBMGLKUQZVSAIL5CPDDAWSUY7MAKXISHMOZEVLMBUWBMFGHRJSR4WYRF",
    "CC4VF5DW": "CC4VF5DWLP7BITBPT4VMXP3SZ3FSTVMHG2B73Q4ZACAL7DMNVUX3EGL4",
    "CB5OTV4G": "CB5OTV4GV24T5USEZHFVYGC3F4A4MPUQ3LN56E76UK2IT7MJ6QXW4TFS",
}
PEG_USDC = ("USDC (aggregator base, contract CCW67TSZ)", "assumes_usdc_eq_usd")
PEG_USD = ("USD (hardcoded in the bridge wrapper)", "yes")

rows_in = list(csv.DictReader(open("raw/reserves53.csv")))
for r in rows_in:
    if r["underlying"]:
        LEAF_ADDR[r["underlying"][:8]] = r["underlying"]

out = []
for r in rows_in:
    pool, a, p, st = r["pool"][:8], r["asset"], r["asset"][:8], r["resolve_status"]
    leaf = key = path = peg = ""
    flags = []
    unit = usd = ""
    if st == "resolved":
        leaf, key = r["underlying"][:8], r["asked_as"]
        path = f"{r['pool_oracle'][:8]}(aggregator, index {r['oracle_index']}) -> {leaf}"
    elif st == "base-asset":
        peg, (unit, usd) = "base_identity", PEG_USDC
        path = f"{r['pool_oracle'][:8]}(aggregator): asset == base, price 1.0 by construction"
    elif st == "asset-not-configured":
        peg, (unit, usd) = "admin_declared_base_asset", PEG_USDC
        path = f"{r['pool_oracle'][:8]}(aggregator): listed in BaseAssets, price 1.0 of base (add_base_asset)"
    else:
        w = r["pool_oracle"][:8]
        if w in ("CAD2MCFU", "CBRSGBE2"):
            if p in ("CBZPEXQL", "CBKGPWGK"):
                peg, (unit, usd) = "admin_declared_usd_bridge", PEG_USD
                path = f"{w}(bridge wrapper): BRIDGE(asset) = Other:USD, returns hardcoded 1.0"
                if p == ORACLE_CONTRACT_AS_RESERVE:
                    flags.append("reserve_asset_is_not_a_token")
            else:
                leaf, key = "CALI2BYU", "Stellar:" + a
                path = f"{w}(bridge wrapper) -> CALI2BYU"
                flags.append("via_wrapper")
        elif w == "CDCFT5QD":
            flags.append("via_proxy")
            if p == "CAS3J7GY":
                leaf, key, path = "CAFJZQWS", "Other:XLM", "CDCFT5QD(proxy, Free) -> CAFJZQWS"
            else:
                leaf = "CB5OTV4G"
                key = {"CDIKURWH": "Other:USD", "CBN3NCJS": "Other:EUR", "CBCO65UO": "Other:GBP"}[p]
                path = "CDCFT5QD(proxy, Paid) -> CB5OTV4G"
                # Decision sheet D5, 29 November 2026: these three routes are marked
                # unsupported. An attribute and not a class (README section 5, D2 of
                # 24 November), and on the route rather than on the oracle (sheet D4 b):
                # XLM through the same proxy ends at Reflector and is not marked.
                flags.append("unsupported")
        elif w == "CBMGLKUQ":
            leaf, key, path = "CBMGLKUQ", "Stellar:" + a, "CBMGLKUQ(direct)"
        elif w == "CC4VF5DW":
            leaf, key, path = "CC4VF5DW", "Stellar:" + a + " (argument ignored by the contract)", "CC4VF5DW(direct)"
        else:
            raise SystemExit(f"unrouted pool oracle {w} for {p}")
    if leaf:
        name, cls, unit, usd, attrs = LEAF[leaf]
        if attrs:
            flags.append(attrs)
    else:
        name, cls = "", "fixed_peg"
    out.append({
        "pool": r["pool"], "pool_status": r["status"], "reserve_asset": a, "symbol": sym.get(a, "?"),
        "supplied": r["supplied"], "path": path, "final_oracle": LEAF_ADDR.get(leaf, ""),
        "final_oracle_name": name,
        "key_asked": key.replace("Stellar:", "Address:").replace("Other:", "Symbol:") if key else "",
        "class": cls, "peg_basis": peg, "price_unit": unit, "usd_comparable": usd,
        "reason_code": "", "attributes": ";".join(flags),
    })

cols = list(out[0])
with open("classification-table.csv", "w", newline="") as f:
    w = csv.DictWriter(f, cols)
    w.writeheader()
    w.writerows(out)
print(len(out), "rows")
print(collections.Counter(o["class"] for o in out))
print(collections.Counter(o["peg_basis"] for o in out if o["peg_basis"]))
