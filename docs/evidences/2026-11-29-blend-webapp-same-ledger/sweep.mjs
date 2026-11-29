// The sweep of the Blend web app AT A STATED LEDGER. SOW 2, Deliverable 1, the web app half of
// "cross-checked ... against the Blend web app at the same ledger".
//
// WHY THIS FILE EXISTS. The app prints no ledger, so the 24 November sweep
// (2026-11-24-blend-webapp-crosscheck/) could only bracket it between two keel passes about three
// and a half minutes apart. But the app reads the chain itself, over JSON-RPC, and every RPC
// response carries `latestLedger`. This sweep records those responses, so the ledger the app
// rendered from is stated rather than inferred.
//
// THE PAIRING RULE. For each (pool, asset) page, the page is opened and keel reads that one pool
// (`keel blend -dry-run -no-discover -seed <one pool>`) AT THE SAME TIME. The page counts only when
// every RPC response the app received while rendering it reports ONE ledger, and keel's reading of
// that reserve reports the same one. Otherwise both are read again, up to ATTEMPTS times. A page
// that never lines up is written as unpaired and is never compared.
//
// Read only: it opens pages and reads their text. It never clicks and never connects a wallet.
// keel is only ever run with -dry-run.
//
// Run from the repository root, with playwright-core installed somewhere outside the repository:
//   PLAYWRIGHT_DIR=<dir holding node_modules/playwright-core> KEEL_BIN=<built keel> \
//     node docs/evidences/2026-11-29-blend-webapp-same-ledger/sweep.mjs
// It writes webapp-sweep.json beside itself. compare.py reads it.
import { createRequire } from "node:module";
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const { chromium } = createRequire(join(process.env.PLAYWRIGHT_DIR, "/"))("playwright-core");
const run = promisify(execFile);
const HERE = dirname(fileURLToPath(import.meta.url));
const CENSUS = JSON.parse(readFileSync("docs/evidences/2026-11-04-blend-v2-pool-census/pools.json", "utf8"));
const CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const ATTEMPTS = 6;
const RES = /^\s+reserve (C\w+) supplied=\S+ borrowed=\S+ ledger=(\d+)/;

// The reserves that hold supply, from the getter cross-check run the same day.
const targets = readFileSync(join(HERE, "../2026-11-29-blend-same-ledger-crosscheck/crosscheck.csv"), "utf8")
  .trim().split("\n").slice(1).map((l) => l.split(","))
  .filter((c) => BigInt(c[6]) > 0n) // keel_b_supply
  .map((c) => ({ pool: c[0], asset: c[2] }));

const tmp = mkdtempSync(join(tmpdir(), "keel-sweep-"));
async function keelRead(pool) {
  const seed = join(tmp, `${pool}.json`);
  writeFileSync(seed, JSON.stringify({ ...CENSUS, pools: CENSUS.pools.filter((p) => p.pool === pool) }));
  const { stdout } = await run(process.env.KEEL_BIN, ["blend", "-dry-run", "-no-discover", "-seed", seed]);
  return stdout;
}

async function appRead(page, pool, asset) {
  const rpc = [];
  const onResponse = async (r) => {
    const q = r.request();
    if (q.method() !== "POST") return;
    let body;
    try { body = JSON.parse(q.postData() || ""); } catch { return; }
    if (!body || !body.method) return;
    let j = {};
    try { j = await r.json(); } catch {}
    rpc.push({ host: new URL(r.url()).host, method: body.method, latestLedger: j?.result?.latestLedger ?? null });
  };
  page.on("response", onResponse);
  await page.goto(`https://mainnet.blend.capital/asset/?poolId=${pool}&assetId=${asset}`, { waitUntil: "domcontentloaded" });
  let loaded = true;
  try {
    // The same wait condition as the 24 November sweep.
    await page.waitForFunction(
      () => /Oracle Price\s*\$[0-9.]+[\s\S]*Total Supplied\s*[0-9][0-9.,]*[kMB]?\s/.test(document.body.innerText),
      null, { timeout: 15000 });
  } catch { loaded = false; }
  await page.waitForTimeout(1500);
  const text = await page.evaluate(() => { const t = document.body.innerText; const i = t.indexOf("Blend App Terms"); return i > 0 ? t.slice(0, i) : t; });
  page.off("response", onResponse);
  return { loaded, text, rpc };
}

const browser = await chromium.launch({ executablePath: CHROME, headless: true });
const page = await browser.newPage();
const out = { startedAt: new Date().toISOString(), assets: [] };
for (const { pool, asset } of targets) {
  let rec = null;
  for (let attempt = 1; attempt <= ATTEMPTS; attempt++) {
    const readAt = new Date().toISOString();
    const [app, keel] = await Promise.all([appRead(page, pool, asset), keelRead(pool)]);
    const appLedgers = [...new Set(app.rpc.map((r) => r.latestLedger).filter((l) => l != null))].sort();
    const line = keel.split("\n").map((l) => l.match(RES)).find((m) => m && m[1] === asset);
    const keelLedger = line ? Number(line[2]) : null;
    rec = { pool, asset, attempt, readAt, loaded: app.loaded, appLedgers, keelLedger,
            rpcHosts: [...new Set(app.rpc.map((r) => r.host))].sort(), rpcCalls: app.rpc.length,
            paired: appLedgers.length === 1 && appLedgers[0] === keelLedger, text: app.text, keel };
    if (rec.paired || !app.loaded) break;
  }
  out.assets.push(rec);
  console.error(`${pool.slice(0, 8)} ${asset.slice(0, 8)} attempt=${rec.attempt} loaded=${rec.loaded} app=${rec.appLedgers.join("/")} keel=${rec.keelLedger} paired=${rec.paired}`);
}
out.finishedAt = new Date().toISOString();
await browser.close();
rmSync(tmp, { recursive: true });
writeFileSync(join(HERE, "webapp-sweep.json"), JSON.stringify(out, null, 1));
