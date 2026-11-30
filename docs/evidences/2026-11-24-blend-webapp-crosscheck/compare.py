#!/usr/bin/env python3
"""Compare keel's Blend reserve readings with what the Blend web app displays.

SOW 2, Deliverable 1: exposure figures for at least 10 reserves cross-checked "against the
Blend web app at the same ledger". The app prints no ledger, so keel reads every reserve
BEFORE and AFTER the app is read, and a displayed figure is accepted only if it is
consistent with a keel value somewhere in that window.

HOW A DISPLAYED FIGURE IS COMPARED. The app rounds, for example "698.78M" or "723.94k".
That display stands for an interval: the displayed number plus or minus half of its last
shown digit. A figure matches when that interval overlaps the interval between keel's
reading before and keel's reading after. The tolerance is therefore the app's own
rounding and not a number chosen here. Percentages and the reserve index are compared
exactly after the app's own rounding to two decimals.

Usage (the sweep of the app is done between the two passes, by hand or by tool):
    python3 compare.py before        # keel pass A, writes keel-before.txt and targets.json
    ... read the app, writing webapp-*.json beside this file ...
    python3 compare.py after         # keel pass B, writes keel-after.txt
    python3 compare.py compare       # writes crosscheck-webapp.csv and prints the summary
"""
import csv
import glob
import json
import re
import subprocess
import sys
from datetime import datetime, timezone
from decimal import Decimal, ROUND_HALF_UP
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]

POOL = re.compile(r"^read\s+(C\w+) status=(.+?) reserves=\d+ ledger=(\d+)")
RES = re.compile(
    r"^\s+reserve (C\w+) supplied=(\S+) borrowed=(\S+) ledger=(\d+) "
    r"b_supply=(\d+) b_rate=(\d+) d_supply=(\d+) d_rate=(\d+)"
)
CFG = re.compile(
    r"^\s+config index=(\w+) c_factor=(\w+) l_factor=(\w+) enabled=(\w+) supply_cap=(\S+)"
)
MULT = {"": Decimal(1), "k": Decimal(1000), "M": Decimal(10) ** 6, "B": Decimal(10) ** 9}


def keel_pass(label):
    started = datetime.now(timezone.utc).isoformat()
    out = subprocess.run(
        ["go", "run", "./cmd/keel", "blend", "-dry-run", "-no-discover"],
        cwd=REPO, capture_output=True, text=True, check=True,
    ).stdout
    finished = datetime.now(timezone.utc).isoformat()
    (HERE / f"keel-{label}.txt").write_text(f"# started {started}\n# finished {finished}\n{out}")
    return parse_keel(out)


def parse_keel(text):
    rows, pool, last = {}, None, None
    for line in text.splitlines():
        m = POOL.match(line)
        if m:
            pool = m.group(1)
            continue
        m = RES.match(line)
        if m and pool:
            last = (pool, m.group(1))
            rows[last] = {
                "supplied": Decimal(m.group(2)), "borrowed": Decimal(m.group(3)),
                "ledger": int(m.group(4)), "b_supply": int(m.group(5)), "d_supply": int(m.group(7)),
            }
            continue
        m = CFG.match(line)
        if m and last:
            rows[last].update(index=m.group(1), c_factor=m.group(2), l_factor=m.group(3),
                              enabled=m.group(4), supply_cap=m.group(5))
    return rows


def load_keel(label):
    return parse_keel((HERE / f"keel-{label}.txt").read_text())


def display_interval(text):
    """'698.78M' -> (low, high): the number the app printed, plus or minus half its last digit."""
    m = re.fullmatch(r"\$?([0-9][0-9,]*(?:\.([0-9]+))?)\s*([kMB]?)", text.strip())
    if not m:
        return None
    mult = MULT[m.group(3)]
    digits = len(m.group(2) or "")
    centre = Decimal(m.group(1).replace(",", "")) * mult
    half = Decimal(5) * (Decimal(10) ** (-(digits + 1))) * mult
    return centre - half, centre + half


def overlaps(a, b):
    return a[0] <= b[1] and b[0] <= a[1]


def field(text, label):
    """The value printed after a label in the app's page text."""
    m = re.search(re.escape(label) + r"\s+([^\n]+)", text)
    return m.group(1).strip() if m else None


def pct(raw):
    """A factor with 7 decimals ('7500000') as the app's percentage text ('75.00%')."""
    return str((Decimal(raw) / Decimal(100000)).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)) + "%"


def liability_pct(raw):
    """The app shows the liability factor as the reciprocal of l_factor ('133.33%'), and
    as an infinity sign when l_factor is 0, where the reciprocal does not exist."""
    if Decimal(raw) == 0:
        return "\u221e%"
    return str((Decimal(10) ** 9 / Decimal(raw)).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)) + "%"


def window(a, b):
    return (min(a, b), max(a, b))


def main():
    cmd = sys.argv[1] if len(sys.argv) > 1 else ""
    if cmd == "before":
        rows = keel_pass("before")
        targets = sorted(k for k, v in rows.items() if v["supplied"] > 0)
        (HERE / "targets.json").write_text(json.dumps([{"pool": p, "asset": a} for p, a in targets], indent=1))
        pools = sorted({p for p, _ in targets})
        print(f"{len(rows)} reserves read, {len(targets)} hold supply, {len(pools)} pools")
        return 0
    if cmd == "after":
        keel_pass("after")
        print("wrote keel-after.txt")
        return 0
    if cmd != "compare":
        print(__doc__)
        return 2

    before, after = load_keel("before"), load_keel("after")
    pages = {}
    for f in sorted(glob.glob(str(HERE / "webapp-*.json"))):
        for item in json.loads(Path(f).read_text()).get("assets", []):
            pages[(item["pool"], item["asset"])] = item
    prices = {}  # collected for the CSV; no sum is made from them
    results, counts = [], {"MATCH": 0, "DIFFERS": 0, "NOT SHOWN": 0, "NOT READ": 0}
    for key in sorted(k for k, v in before.items() if v["supplied"] > 0):
        a, b = before[key], after.get(key)
        item = pages.get(key)
        if item is None or b is None:
            counts["NOT READ"] += 1
            results.append((key, a, b, {}, {}, "NOT READ", "no page text or no second keel read"))
            continue
        t = item["text"]
        if not item.get("loaded"):
            # The app rendered no reserve data. That is a fact about the app, not a
            # difference between two readings, and it is counted apart.
            counts["NOT SHOWN"] += 1
            results.append((key, a, b, {}, item, "NOT SHOWN", "the app rendered no reserve data for this page"))
            continue
        seen = {
            "supplied": field(t, "Total Supplied"), "borrowed": field(t, "Total Borrowed"),
            "price": field(t, "Oracle Price"), "cf": field(t, "Collateral Factor"),
            "lf": field(t, "Liability Factor"), "index": field(t, "Reserve Index"),
            "cap": field(t, "Supply Cap"), "status": field(t, "Status"),
        }
        notes, ok = [], True
        for name, k in (("supplied", "supplied"), ("borrowed", "borrowed")):
            iv = display_interval(seen[name] or "")
            lo, hi = window(a[k], b[k])
            if iv is None or not overlaps(iv, (lo, hi)):
                ok = False
                notes.append(f"{name}: app {seen[name]!r}, keel {lo}..{hi}")
        for name, expect in (("cf", pct(a["c_factor"])), ("lf", liability_pct(a["l_factor"])),
                             ("index", a["index"])):
            if (seen[name] or "") != expect:
                ok = False
                notes.append(f"{name}: app {seen[name]!r}, keel {expect!r}")
        if (seen["status"] == "Enabled") != (a["enabled"] == "true"):
            ok = False
            notes.append(f"status: app {seen['status']!r}, keel enabled={a['enabled']}")
        cap_iv = display_interval(seen["cap"] or "")
        if cap_iv is None or not overlaps(cap_iv, (Decimal(a["supply_cap"]), Decimal(a["supply_cap"]))):
            ok = False
            notes.append(f"supply_cap: app {seen['cap']!r}, keel {a['supply_cap']}")
        try:
            prices[key] = Decimal((seen["price"] or "").lstrip("$"))
        except Exception:
            prices[key] = None
        verdict = "MATCH" if ok else "DIFFERS"
        counts[verdict] += 1
        results.append((key, a, b, seen, item, verdict, "; ".join(notes)))

    with open(HERE / "crosscheck-webapp.csv", "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["pool", "asset", "keel_ledger_before", "keel_ledger_after", "app_read_at",
                    "supplied_keel_before", "supplied_keel_after", "supplied_app",
                    "borrowed_keel_before", "borrowed_keel_after", "borrowed_app",
                    "collateral_factor_app", "liability_factor_app", "reserve_index_app",
                    "supply_cap_app", "status_app", "oracle_price_app", "verdict", "note"])
        for key, a, b, seen, item, verdict, note in results:
            w.writerow([key[0], key[1], a["ledger"], b["ledger"] if b else "", item.get("readAt", "") if item else "",
                        a["supplied"], b["supplied"] if b else "", seen.get("supplied", ""),
                        a["borrowed"], b["borrowed"] if b else "", seen.get("borrowed", ""),
                        seen.get("cf", ""), seen.get("lf", ""), seen.get("index", ""),
                        seen.get("cap", ""), seen.get("status", ""), seen.get("price", ""), verdict, note])

    print(f"{len(results)} reserves with supply: {counts}")
    for key, a, b, seen, item, verdict, note in results:
        if verdict != "MATCH":
            print(f"  {verdict} {key[0][:8]} {key[1][:8]}: {note}")
    return 0 if counts["DIFFERS"] == 0 and counts["NOT READ"] == 0 else 1  # NOT SHOWN is reported, not failed


if __name__ == "__main__":
    sys.exit(main())
