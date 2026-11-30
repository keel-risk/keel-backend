#!/usr/bin/env python3
"""Cross-check keel's Blend reserve readings against the Stellar CLI.

SOW 2, Deliverable 1: exposure figures for at least 10 reserves cross-checked against
Blend pool contract getters called directly over RPC. This calls the same getter,
`get_reserve`, through a different program (the Rust `stellar` CLI) and compares.

WHY THE CLI READING IS BRACKETED. The CLI does not print the ledger it read, so "at
the same ledger" cannot be stated for it directly. Instead keel reads every reserve
BEFORE and AFTER the CLI calls. A CLI reading is accepted as the same state only if
`b_supply` and `d_supply` (which change only when a user acts, never by interest) are
identical in all three readings, and each rate lies between its two keel readings
(rates only move forward as interest accrues). A reserve whose supply changed between
the two keel reads is reported INCONCLUSIVE and is never counted as a match.

Run from anywhere:  python3 crosscheck.py
Needs: go, the `stellar` CLI, network access. Writes crosscheck.csv beside this file.
"""
import csv
import json
import re
import subprocess
import sys
from decimal import Decimal
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]  # docs/evidences/<this dir> -> repository root
RPC = "https://mainnet.sorobanrpc.com"
PASSPHRASE = "Public Global Stellar Network ; September 2015"
SOURCE = "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7"  # public, never signs

POOL = re.compile(r"^read\s+(C\w+) status=(.+?) reserves=\d+ ledger=(\d+)")
RES = re.compile(
    r"^\s+reserve (C\w+) supplied=(\S+) borrowed=(\S+) ledger=(\d+) "
    r"b_supply=(\d+) b_rate=(\d+) d_supply=(\d+) d_rate=(\d+)"
)


def keel_pass():
    out = subprocess.run(
        ["go", "run", "./cmd/keel", "blend", "-dry-run", "-no-discover"],
        cwd=REPO, capture_output=True, text=True, check=True,
    ).stdout
    rows, pool, status = {}, None, None
    for line in out.splitlines():
        m = POOL.match(line)
        if m:
            pool, status = m.group(1), m.group(2)
            continue
        m = RES.match(line)
        if m and pool:
            rows[(pool, m.group(1))] = {
                "status": status, "supplied": Decimal(m.group(2)), "borrowed": Decimal(m.group(3)),
                "ledger": int(m.group(4)), "b_supply": int(m.group(5)), "b_rate": int(m.group(6)),
                "d_supply": int(m.group(7)), "d_rate": int(m.group(8)),
            }
    return rows


def cli_read(pool, asset):
    out = subprocess.run(
        ["stellar", "contract", "invoke", "--id", pool, "--rpc-url", RPC,
         "--network-passphrase", PASSPHRASE, "--source-account", SOURCE, "--send=no",
         "--", "get_reserve", "--asset", asset],
        capture_output=True, text=True, check=True,
    ).stdout
    d = json.loads(out)["data"]
    return {k: int(d[k]) for k in ("b_supply", "b_rate", "d_supply", "d_rate", "last_time")}


def verdict(a, c, b):
    if a["b_supply"] != b["b_supply"] or a["d_supply"] != b["d_supply"]:
        return "INCONCLUSIVE", "supply changed between the two keel reads"
    if c["b_supply"] != a["b_supply"] or c["d_supply"] != a["d_supply"]:
        return "DIFFERS", "supply differs between the CLI and keel while keel's two reads agree"
    for k in ("b_rate", "d_rate"):
        lo, hi = sorted((a[k], b[k]))
        if not lo <= c[k] <= hi:
            return "DIFFERS", f"{k} of the CLI is outside the two keel reads"
    return "MATCH", ""


def main():
    print("pass A (keel)...", flush=True)
    before = keel_pass()
    targets = sorted(k for k, v in before.items() if v["supplied"] > 0)
    print(f"{len(before)} reserves read, {len(targets)} hold supply; calling the CLI on each...", flush=True)
    cli = {}
    for i, (pool, asset) in enumerate(targets, 1):
        cli[(pool, asset)] = cli_read(pool, asset)
        print(f"  cli {i}/{len(targets)} {pool[:8]} {asset[:8]}", flush=True)
    print("pass B (keel)...", flush=True)
    after = keel_pass()

    path = HERE / "crosscheck.csv"
    counts = {"MATCH": 0, "DIFFERS": 0, "INCONCLUSIVE": 0}
    with open(path, "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["pool", "asset", "pool_status", "ledger_before", "ledger_after",
                    "b_supply_before", "b_supply_cli", "b_supply_after",
                    "d_supply_before", "d_supply_cli", "d_supply_after",
                    "b_rate_before", "b_rate_cli", "b_rate_after",
                    "d_rate_before", "d_rate_cli", "d_rate_after",
                    "cli_last_time", "verdict", "note"])
        for key in targets:
            a, c, b = before[key], cli[key], after[key]
            v, note = verdict(a, c, b)
            counts[v] += 1
            w.writerow([key[0], key[1], a["status"], a["ledger"], b["ledger"],
                        a["b_supply"], c["b_supply"], b["b_supply"],
                        a["d_supply"], c["d_supply"], b["d_supply"],
                        a["b_rate"], c["b_rate"], b["b_rate"],
                        a["d_rate"], c["d_rate"], b["d_rate"],
                        c["last_time"], v, note])
    print(f"\n{len(targets)} reserves with supply: {counts}")
    print(f"wrote {path}")
    return 0 if counts["DIFFERS"] == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
