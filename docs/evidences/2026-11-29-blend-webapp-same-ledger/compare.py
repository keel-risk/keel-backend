#!/usr/bin/env python3
"""Compare what the Blend web app displayed with keel's reading AT THE SAME LEDGER.

Reads webapp-sweep.json (written by sweep.mjs) and writes crosscheck-webapp.csv.

THE RULES ARE NOT RESTATED HERE. They are imported from the 24 November comparison
(2026-11-24-blend-webapp-crosscheck/compare.py): a displayed amount stands for the shown
number plus or minus half its last digit, percentages and the index are compared after the
app's own rounding, and the liability factor is the reciprocal of l_factor. A second copy of
a tolerance rule drifts, so this file calls the first one.

What changes is the keel side. There, keel's window was the interval between a reading
before the app and one after it. Here it is ONE reading, taken at the ledger every RPC
response of the page reported, so the window has zero width. A page whose ledgers did not
line up (`paired` false) is counted UNPAIRED and is not compared at all, and a page the app
rendered no reserve data for is NOT SHOWN, as before.

Run from the repository root:
    python3 docs/evidences/2026-11-29-blend-webapp-same-ledger/compare.py
"""
import csv
import importlib.util
import json
from decimal import Decimal
from pathlib import Path

HERE = Path(__file__).resolve().parent
FIRST = HERE.parent / "2026-11-24-blend-webapp-crosscheck" / "compare.py"
spec = importlib.util.spec_from_file_location("first_compare", FIRST)
first = importlib.util.module_from_spec(spec)
spec.loader.exec_module(first)


def main():
    sweep = json.loads((HERE / "webapp-sweep.json").read_text())
    counts = {"MATCH": 0, "DIFFERS": 0, "UNPAIRED": 0, "NOT SHOWN": 0}
    rows = []
    for item in sweep["assets"]:
        key = (item["pool"], item["asset"])
        base = {"pool": key[0], "asset": key[1], "attempt": item["attempt"], "app_read_at": item["readAt"],
                "app_ledgers": "/".join(map(str, item["appLedgers"])), "keel_ledger": item["keelLedger"],
                "rpc_hosts": " ".join(item["rpcHosts"])}
        if not item["loaded"]:
            counts["NOT SHOWN"] += 1
            rows.append({**base, "verdict": "NOT SHOWN", "note": "the app rendered no reserve data for this page"})
            continue
        if not item["paired"]:
            counts["UNPAIRED"] += 1
            rows.append({**base, "verdict": "UNPAIRED", "note": "the page's RPC ledgers and keel's never coincided"})
            continue
        k = first.parse_keel(item["keel"])[key]
        t = item["text"]
        seen = {
            "supplied": first.field(t, "Total Supplied"), "borrowed": first.field(t, "Total Borrowed"),
            "price": first.field(t, "Oracle Price"), "cf": first.field(t, "Collateral Factor"),
            "lf": first.field(t, "Liability Factor"), "index": first.field(t, "Reserve Index"),
            "cap": first.field(t, "Supply Cap"), "status": first.field(t, "Status"),
        }
        notes = []
        for name in ("supplied", "borrowed"):
            iv = first.display_interval(seen[name] or "")
            if iv is None or not first.overlaps(iv, (k[name], k[name])):
                notes.append(f"{name}: app {seen[name]!r}, keel {k[name]}")
        for name, expect in (("cf", first.pct(k["c_factor"])), ("lf", first.liability_pct(k["l_factor"])),
                             ("index", k["index"])):
            if (seen[name] or "") != expect:
                notes.append(f"{name}: app {seen[name]!r}, keel {expect!r}")
        if (seen["status"] == "Enabled") != (k["enabled"] == "true"):
            notes.append(f"status: app {seen['status']!r}, keel enabled={k['enabled']}")
        cap = Decimal(k["supply_cap"])
        cap_iv = first.display_interval(seen["cap"] or "")
        if cap_iv is None or not first.overlaps(cap_iv, (cap, cap)):
            notes.append(f"supply_cap: app {seen['cap']!r}, keel {k['supply_cap']}")
        verdict = "DIFFERS" if notes else "MATCH"
        counts[verdict] += 1
        rows.append({**base, "supplied_keel": k["supplied"], "supplied_app": seen["supplied"],
                     "borrowed_keel": k["borrowed"], "borrowed_app": seen["borrowed"],
                     "collateral_factor_app": seen["cf"], "liability_factor_app": seen["lf"],
                     "reserve_index_app": seen["index"], "supply_cap_app": seen["cap"],
                     "status_app": seen["status"], "oracle_price_app": seen["price"],
                     "verdict": verdict, "note": "; ".join(notes)})

    cols = []
    for r in rows:
        cols += [c for c in r if c not in cols]
    with open(HERE / "crosscheck-webapp.csv", "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols)
        w.writeheader()
        w.writerows(rows)
    print(json.dumps(counts, sort_keys=True))
    for r in rows:
        if r["verdict"] == "DIFFERS":
            print(r["pool"][:8], r["asset"][:8], r["note"])


if __name__ == "__main__":
    main()
