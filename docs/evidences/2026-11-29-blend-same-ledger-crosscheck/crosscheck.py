#!/usr/bin/env python3
"""Cross-check keel's Blend reserve readings against two RPC providers AT THE SAME LEDGER.

SOW 2, Deliverable 1: exposure figures for at least 10 reserves cross-checked against
Blend pool contract getters called directly over RPC, at the same ledger.

WHY THIS FILE EXISTS. The 24 November check (2026-11-24-blend-reserve-crosscheck/) used
the stellar CLI, which prints no ledger, so it could only BRACKET the CLI reading between
two keel passes. And it used one RPC provider for both sides. This one fixes both:

  - It calls simulateTransaction over raw JSON-RPC. The response carries `latestLedger`,
    the ledger the simulation ran against, so the ledger is stated, not inferred.
  - It asks two providers: A is keel's own default, B is a different operator. A wrong
    state served by one provider would show as a difference between A and B.

THE PAIRING RULE. keel reads one pool (`keel blend -dry-run -no-discover -seed <one pool>`)
and prints the ledger of every reserve. Both providers are then asked for every reserve
of that pool at once. A reserve is compared only when keel's ledger, A's ledger and B's
ledger are the SAME number. Otherwise it is read again, up to ATTEMPTS times, and a
reserve that never lines up is reported as UNPAIRED, never as a match.

WHAT IS COMPARED. The four raw integers of `get_reserve().data` (b_supply, b_rate,
d_supply, d_rate), and keel's `supplied` and `borrowed` against
floor(b_supply * b_rate / 10^12) and CEIL(d_supply * d_rate / 10^12) divided by
10^decimals. The floor is the rule DEC-025 section 3.1 states; the ceiling is the pool
contract's to_asset_from_d_token (fixed_mul_ceil), a debt rounded in the pool's favour.
The divisor 10^12 is the Blend v2 SCALAR_12 used for b_rate and d_rate.

THE FIRST RUN OF THIS SCRIPT, 29 November 2026, used the floor for `borrowed` as well and
reported 20 DIFFERS. Every one was keel's ceiling against the script's floor, one smallest
unit apart, and keel was right. The script was corrected and the whole run repeated; the
CSV beside this file is the repeated run, not the first one patched.

The tx envelope is built by the stellar CLI with --build-only and only ever simulated.
Nothing is signed or sent. SOURCE is a public account used as a placeholder.

Run from the repository root:
    python3 docs/evidences/2026-11-29-blend-same-ledger-crosscheck/crosscheck.py
"""

import csv
import json
import re
import subprocess
import sys
import tempfile
import time
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from decimal import Decimal
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]  # docs/evidences/<this dir> -> repository root
SEED = REPO / "docs/evidences/2026-11-04-blend-v2-pool-census/pools.json"
PROVIDERS = {
    "A": "https://mainnet.sorobanrpc.com",  # keel's default (-rpc)
    "B": "https://rpc.ankr.com/stellar_soroban",
}
PASSPHRASE = "Public Global Stellar Network ; September 2015"
SOURCE = "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7"  # public, never signs
ATTEMPTS = 8
SCALAR_12 = 10**12
FIELDS = ("b_supply", "b_rate", "d_supply", "d_rate")

POOL = re.compile(r"^read\s+(C\w+) status=(.+?) reserves=\d+ ledger=(\d+)")
RES = re.compile(
    r"^\s+reserve (C\w+) supplied=(\S+) borrowed=(\S+) ledger=(\d+) "
    r"b_supply=(\d+) b_rate=(\d+) d_supply=(\d+) d_rate=(\d+)"
)


def keel_read(binary, pool_entry, census):
    """One keel pass over a single pool. Returns {asset: row}."""
    with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as f:
        json.dump({**census, "pools": [pool_entry]}, f)
        seed = f.name
    out = subprocess.run(
        [binary, "blend", "-dry-run", "-no-discover", "-seed", seed],
        cwd=REPO, capture_output=True, text=True, check=True,
    ).stdout
    Path(seed).unlink()
    rows, status = {}, None
    for line in out.splitlines():
        m = POOL.match(line)
        if m:
            status = m.group(2)
            continue
        m = RES.match(line)
        if m:
            rows[m.group(1)] = {
                "status": status, "supplied": m.group(2), "borrowed": m.group(3),
                "ledger": int(m.group(4)),
                **{k: int(m.group(5 + i)) for i, k in enumerate(FIELDS)},
            }
    return rows


def retried(fn, *args, tries=4):
    """A network call that failed is asked again; only the last failure is raised. A retry
    can never turn a mismatch into a match, because the pairing rule runs on what comes back."""
    for i in range(tries):
        try:
            return fn(*args)
        except Exception:
            if i == tries - 1:
                raise
            time.sleep(2 * (i + 1))


def build_tx(pool, asset):
    return subprocess.run(
        ["stellar", "contract", "invoke", "--id", pool, "--rpc-url", PROVIDERS["A"],
         "--network-passphrase", PASSPHRASE, "--source-account", SOURCE, "--build-only",
         "--", "get_reserve", "--asset", asset],
        capture_output=True, text=True, check=True,
    ).stdout.strip()


def simulate(url, tx):
    body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "simulateTransaction",
                       "params": {"transaction": tx}}).encode()
    req = urllib.request.Request(url, body, {"content-type": "application/json",
                                             "user-agent": "keel-crosscheck"})
    with urllib.request.urlopen(req, timeout=30) as r:
        res = json.load(r)["result"]
    if res.get("error"):
        raise RuntimeError(res["error"])
    return int(res["latestLedger"]), res["results"][0]["xdr"]


def decode(xdr):
    out = subprocess.run(["stellar", "xdr", "decode", "--type", "ScVal", "--output", "json"],
                         input=xdr, capture_output=True, text=True, check=True).stdout
    top = {e["key"]["symbol"]: e["val"] for e in json.loads(out)["map"]}
    data = {e["key"]["symbol"]: e["val"] for e in top["data"]["map"]}
    cfg = {e["key"]["symbol"]: e["val"] for e in top["config"]["map"]}
    return {**{k: int(data[k]["i128"]) for k in FIELDS}, "decimals": int(cfg["decimals"]["u32"])}


def units(base, rate, decimals, up=False):
    q = -(-base * rate // SCALAR_12) if up else base * rate // SCALAR_12
    return Decimal(q).scaleb(-decimals)


def main():
    binary = Path(tempfile.gettempdir()) / "keel-crosscheck-bin"
    subprocess.run(["go", "build", "-o", str(binary), "./cmd/keel"], cwd=REPO, check=True)
    census = json.loads(SEED.read_text())
    rows = []
    pool_exec = ThreadPoolExecutor(max_workers=16)
    for entry in census["pools"]:
        pool = entry["pool"]
        txs, pending = {}, None
        for attempt in range(1, ATTEMPTS + 1):
            keel = retried(keel_read, str(binary), entry, census)
            if pending is None:
                pending = set(keel)
                txs = {a: retried(build_tx, pool, a) for a in sorted(pending)}
                keel = retried(keel_read, str(binary), entry, census)  # building took time; read again
            jobs = {(a, p): pool_exec.submit(retried, simulate, url, txs[a])
                    for a in sorted(pending) for p, url in PROVIDERS.items()}
            got = {k: f.result() for k, f in jobs.items()}
            for a in sorted(pending):
                k = keel[a]
                (la, xa), (lb, xb) = got[(a, "A")], got[(a, "B")]
                if not (k["ledger"] == la == lb):
                    continue
                ra, rb = decode(xa), decode(xb)
                dec = ra["decimals"]
                checks = {f: k[f] == ra[f] == rb[f] for f in FIELDS}
                checks["supplied"] = Decimal(k["supplied"]) == units(ra["b_supply"], ra["b_rate"], dec)
                checks["borrowed"] = Decimal(k["borrowed"]) == units(ra["d_supply"], ra["d_rate"], dec, up=True)
                bad = [f for f, ok in checks.items() if not ok]
                rows.append({
                    "pool": pool, "pool_status": k["status"], "asset": a, "ledger": la,
                    "attempt": attempt, "decimals": dec,
                    **{f"keel_{f}": k[f] for f in FIELDS},
                    **{f"a_{f}": ra[f] for f in FIELDS},
                    **{f"b_{f}": rb[f] for f in FIELDS},
                    "keel_supplied": k["supplied"], "keel_borrowed": k["borrowed"],
                    "verdict": "MATCH" if not bad else "DIFFERS", "differs_on": " ".join(bad),
                })
                pending.discard(a)
            if not pending:
                break
        for a in sorted(pending):
            rows.append({"pool": pool, "asset": a, "verdict": "UNPAIRED", "attempt": ATTEMPTS})
        done = sum(1 for r in rows if r["pool"] == pool)
        print(f"{pool[:8]} {done} reserve(s), unpaired {len(pending)}", file=sys.stderr)

    cols = []
    for r in rows:
        cols += [c for c in r if c not in cols]
    with open(HERE / "crosscheck.csv", "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols)
        w.writeheader()
        w.writerows(rows)
    tally = {}
    for r in rows:
        tally[r["verdict"]] = tally.get(r["verdict"], 0) + 1
    print(json.dumps(tally, sort_keys=True))
    binary.unlink()


if __name__ == "__main__":
    main()
