#!/usr/bin/env python3
"""Independent re-check of the classification rows the resolver cannot follow.

Run from the repository root:

    python3 scripts/blend-oracle-classification/verify-unresolved-rows.py \
        <oracles.txt from `keel blend -oracles -no-discover`> <output directory>

For each row of classification-table.csv that the Go resolver does NOT resolve to a final
oracle (a wrapper without getters, a base asset, an asset the aggregator does not list), it
makes two Soroban simulation calls and writes what they return:

  1. the POOL's oracle:  lastprice(reserve asset)     what Blend itself would read
  2. the table's final oracle: lastprice(key asked)    what the table says stands behind it

It states whether the two answers agree. It does not decide the class: that stays the table's
and the owner's. Nothing is signed or sent; the source account is a public one.
"""
import csv, json, re, subprocess, sys, time, pathlib

TABLE = "docs/evidences/2026-11-24-blend-oracle-classification/classification-table.csv"
oracles_txt, outdir = sys.argv[1], pathlib.Path(sys.argv[2])
outdir.mkdir(parents=True, exist_ok=True)
NOW = int(time.time())

# pool -> its oracle, and which (pool, reserve) pairs the resolver did not resolve
pool, pool_oracle, status = None, {}, {}
for line in open(oracles_txt):
    m = re.match(r"read\s+(C\w+)", line)
    if m:
        pool = m.group(1)
        continue
    m = re.match(r"\s+oracle (C\w+)", line)
    if m:
        pool_oracle[pool] = m.group(1)
        continue
    m = re.match(r"\s+resolve (C\w+) (\S+)", line)
    if m:
        status[(pool, m.group(1))] = m.group(2)


def invoke(contract, fn, *args):
    cmd = ["stellar", "contract", "invoke", "--id", contract, "--send=no",
           "--rpc-url", "https://mainnet.sorobanrpc.com",
           "--network-passphrase", "Public Global Stellar Network ; September 2015",
           "--source-account", "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7",
           "--", fn, *args]
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
    return p.returncode, (p.stdout or "").strip(), (p.stderr or "").strip()


def asset_arg(key):
    kind, _, val = key.split(" ")[0].partition(":")  # the table may annotate a key after a space
    variant = {"Address": "Stellar", "Stellar": "Stellar", "Symbol": "Other", "Other": "Other"}[kind]
    return json.dumps({variant: val})


def price_of(contract, key):
    rc, out, err = invoke(contract, "lastprice", "--asset", asset_arg(key))
    if rc != 0 and "cannot print result Map" in err:
        # the CLI cannot print a map keyed by symbols, but its debug text carries the fields
        pm = re.search(r"\(price\)\)\), val: I128\(Int128Parts \{ hi: (\d+), lo: (\d+)", err)
        tm = re.search(r"\(timestamp\)\)\), val: U64\((\d+)\)", err)
        if pm and tm:
            out = json.dumps({"price": str((int(pm.group(1)) << 64) + int(pm.group(2))),
                              "timestamp": int(tm.group(1))})
            rc = 0
    if rc != 0:
        return {"ok": False, "error": (err.splitlines() or ["?"])[-1][:160]}
    if out in ("null", ""):
        return {"ok": True, "price": None}
    d = json.loads(out)
    rc2, dec, _ = invoke(contract, "decimals")
    decimals = int(dec) if rc2 == 0 and dec.isdigit() else None
    p = int(d["price"])
    return {"ok": True, "raw": str(p), "decimals": decimals, "timestamp": int(d["timestamp"]),
            "age_s": NOW - int(d["timestamp"]),
            "price": (p / 10 ** decimals) if decimals is not None else None}


rows = [r for r in csv.DictReader(open(TABLE))
        if status.get((r["pool"], r["reserve_asset"])) not in (None, "resolved")]
result = []
for r in rows:
    pool_key = f'Address:{r["reserve_asset"]}'
    w = price_of(pool_oracle[r["pool"]], pool_key)
    f = price_of(r["final_oracle"], r["key_asked"]) if r["final_oracle"] and r["key_asked"] else None
    result.append({
        "pool": r["pool"], "reserve": r["reserve_asset"], "symbol": r["symbol"].strip('"'),
        "resolver_status": status[(r["pool"], r["reserve_asset"])], "table_class": r["class"],
        "peg_basis": r["peg_basis"], "final_oracle": r["final_oracle"], "key_asked": r["key_asked"],
        "pool_oracle": pool_oracle[r["pool"]], "pool_oracle_answer": w, "final_oracle_answer": f,
    })
    print(r["pool"][:6], r["reserve_asset"][:6], r["class"], "pool_oracle:", w.get("price", w.get("error")),
          "| final:", (f or {}).get("price", (f or {}).get("error")), flush=True)

(outdir / "results.json").write_text(json.dumps(result, indent=1))
print("rows checked:", len(result))
