#!/usr/bin/env python3
"""Put the stored Blend reserve readings beside Keel's own figures for the same asset.

Run from the repository root, with the local Postgres up and `keel blend` already run:

    python3 scripts/blend-exposure-evidence/build.py docs/evidences/<dir>

It READS the database and the public Keel API and writes the evidence directory. It
computes NO ratio and NO verdict: the comparison rule is a draft, and the ordering rule of
CLAUDE.md says no comparison is written before its expected values exist in
testdata/fixtures. What it prints is two columns of facts side by side, each with its ledger.
"""
import csv, json, pathlib, re, subprocess, sys, urllib.request
from decimal import Decimal

out = pathlib.Path(sys.argv[1])
raw = out / "raw"
raw.mkdir(parents=True, exist_ok=True)
API = "https://api.keels.app/v1"
SYMS = pathlib.Path("docs/evidences/2026-11-24-blend-oracle-classification/raw/asset-symbols.json")


def sh(cmd):
    return subprocess.run(cmd, capture_output=True, text=True, check=True).stdout


# 1. the stored readings: the latest reading of each pool, and its reserves
SQL = """
select p.pool, p.status_label, p.ledger_seq, p.fetched_at, p.methodology_version,
       r.ordinal, r.asset, r.supplied, r.borrowed, r.decimals
from blend_pool_readings p
join blend_reserve_readings r on r.pool_reading_id = p.id
where p.id in (select max(id) from blend_pool_readings group by pool)
order by p.pool, r.ordinal"""
db = sh(["docker", "compose", "exec", "-T", "postgres", "psql", "-U", "keel", "-d", "keel",
         "-At", "-F", "|", "-c", SQL])
(raw / "db-export.txt").write_text(db)
rows = [l.split("|") for l in db.strip().splitlines()]

# 2. Keel's figures, one call, every monitored asset
with urllib.request.urlopen(urllib.request.Request(API + "/assets?limit=200", headers={"User-Agent": "curl/8"})) as r:
    body = r.read().decode()
(raw / "assets.json").write_text(body)
items = json.loads(body)["items"]
keel = {}
for it in items:
    a = it["asset"]
    key = "native" if a["type"] == "native" else f'{a["code"]}:{a["issuer"]}'
    keel[key] = it

# 3. which reserve contract is which monitored asset: the reader's own coverage report
cov = sh(["go", "run", "./cmd/keel", "blend", "-coverage"])
(raw / "coverage.txt").write_text(cov)
contract_to_asset, cur = {}, None
for line in cov.splitlines():
    m = re.match(r"^  (\S+)\s+\d+ reserve row", line)
    if m:
        cur = m.group(1)
    m = re.match(r"^    contract (C[A-Z0-9]{55})", line)
    if m and cur:
        contract_to_asset[m.group(1)] = cur

# 4. a symbol for the reserves Keel does not monitor
syms = {}
for k, v in json.loads(SYMS.read_text()).items():
    v = v.strip('"')
    if re.fullmatch(r"[A-Za-z0-9()\-/ ]{1,40}", v) and "information" not in v:
        syms[k] = v


def scale(v, dec):
    return str(Decimal(v))


header = ["pool", "pool_status", "pool_ledger", "asset_contract", "asset", "supplied", "borrowed",
          "keel_asset_id", "keel_ledger", "keel_mid_price_usdc", "keel_depth_5pct_buy_usdc",
          "keel_max_safe_collateral_usdc", "keel_band", "note"]
table = []
for pool, status, ledger, fetched, mver, ordinal, asset, supplied, borrowed, dec in rows:
    aid = contract_to_asset.get(asset)
    k = keel.get(aid) if aid else None
    sym = syms.get(asset, "")
    if k:
        note = ""
        row = [pool, status, ledger, asset, sym or aid.split(":")[0], supplied, borrowed, aid,
               k["ledgerSeq"], k.get("midPrice") or "", k.get("depth5PctBuySide") or "",
               k.get("maxSafeCollateral") or "", k.get("band") or "", note]
    else:
        row = [pool, status, ledger, asset, sym, supplied, borrowed, "", "", "", "", "", "",
               "not a monitored asset: no Keel figure"]
    table.append(row)

with open(out / "pools-beside-depth.csv", "w", newline="") as f:
    w = csv.writer(f)
    w.writerow(header)
    w.writerows(table)

# summary for the README, printed so the README can quote exact numbers
pools = sorted({r[0] for r in table})
with_supply = [r for r in table if Decimal(r[5]) > 0]
monitored = [r for r in with_supply if r[7]]
print(f"pools {len(pools)}; reserve rows {len(table)}; with supply {len(with_supply)}; "
      f"with a Keel figure {len(monitored)}; without {len(with_supply) - len(monitored)}")
print("pool ledgers", min(int(r[2]) for r in table), "to", max(int(r[2]) for r in table))
print("keel ledgers", min(int(r[8]) for r in monitored), "to", max(int(r[8]) for r in monitored))
print("methodology", sorted({r[4] for r in rows}))
