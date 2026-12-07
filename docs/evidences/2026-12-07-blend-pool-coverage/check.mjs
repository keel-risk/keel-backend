// Blend v2 pool coverage: what the RPC can still prove about the factory's pools.
// Read-only (getHealth, getEvents and simulated calls only; nothing is signed).
//
// Run from keel-mcp (it carries @stellar/stellar-sdk):
//   cd keel-mcp && node ../keel-backend/docs/evidences/2026-12-07-blend-pool-coverage/check.mjs
//
// Writes into raw/:
//   health.json         getHealth, before the events are read: the window's oldest and latest ledger
//   factory-events.json every event the factory emitted in that window, all topics, unfiltered
//   is-pool.json        the factory's is_pool for each census pool, and for two addresses that are not pools
import { createRequire } from 'module';
import { writeFileSync } from 'fs';
const require = createRequire(process.cwd() + '/package.json');
const { xdr, scValToNative, nativeToScVal, rpc, Contract, TransactionBuilder, Account, Networks, BASE_FEE } =
  require('@stellar/stellar-sdk');

const FACTORY = 'CDSYOAVXFY7SM5S64IZPPPYB4GVGGLMQVFREPSQQEZVIWXX5R23G4QSU';
const RPC = 'https://mainnet.sorobanrpc.com';
const RAW = new URL('raw/', import.meta.url).pathname;
const CENSUS = new URL('../2026-11-04-blend-v2-pool-census/pools.json', import.meta.url).pathname;
// Controls for is_pool: the factory itself, and the native XLM asset contract. Neither was
// deployed by the factory, so both must answer false, or a true for the census pools proves nothing.
const NOT_POOLS = [FACTORY, 'CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA'];

async function post(method, params) {
  const res = await fetch(RPC, { method: 'POST', headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: 1, method, params }) });
  const body = await res.json();
  if (body.error) throw new Error(`${method}: ${JSON.stringify(body.error)}`);
  return body.result;
}

const health = await post('getHealth');
writeFileSync(RAW + 'health.json', JSON.stringify(health, null, 2) + '\n');

// Every factory event, not only `deploy`, so a pool announced under another topic would show.
const events = [];
let cursor;
for (;;) {
  const params = { filters: [{ type: 'contract', contractIds: [FACTORY] }], pagination: { limit: 200 } };
  if (cursor) params.pagination.cursor = cursor; else params.startLedger = health.oldestLedger;
  const page = await post('getEvents', params);
  for (const e of page.events) {
    events.push({ id: e.id, ledger: e.ledger, ledgerClosedAt: e.ledgerClosedAt, txHash: e.txHash,
      topics: e.topic.map(t => scValToNative(xdr.ScVal.fromXDR(t, 'base64'))),
      value: String(scValToNative(xdr.ScVal.fromXDR(e.value, 'base64'))) });
  }
  if (page.events.length < 200) { var window = { oldestLedger: health.oldestLedger, latestLedger: page.latestLedger }; break; }
  cursor = page.cursor;
}
writeFileSync(RAW + 'factory-events.json', JSON.stringify({ factory: FACTORY, rpc: RPC, ...window, events }, null, 2) + '\n');

const server = new rpc.Server(RPC);
const src = new Account('GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7', '0');
async function isPool(address) {
  const tx = new TransactionBuilder(src, { fee: BASE_FEE, networkPassphrase: Networks.PUBLIC })
    .addOperation(new Contract(FACTORY).call('is_pool', nativeToScVal(address, { type: 'address' })))
    .setTimeout(30).build();
  const s = await server.simulateTransaction(tx);
  if (s.error) throw new Error(`is_pool ${address}: ${String(s.error).split('\n')[0]}`);
  return { address, isPool: scValToNative(s.result.retval), ledger: s.latestLedger };
}
const census = JSON.parse((await import('fs')).readFileSync(CENSUS, 'utf8')).pools.map(p => p.pool);
const checks = { census: [], controls: [] };
for (const p of census) checks.census.push(await isPool(p));
for (const p of NOT_POOLS) checks.controls.push(await isPool(p));
writeFileSync(RAW + 'is-pool.json', JSON.stringify({ factory: FACTORY, rpc: RPC, ...checks }, null, 2) + '\n');

const topics = events.reduce((m, e) => (m[e.topics[0]] = (m[e.topics[0]] ?? 0) + 1, m), {});
console.log(`window ${window.oldestLedger}..${window.latestLedger}, ${events.length} factory event(s)`, topics);
console.log(`is_pool: census ${checks.census.filter(c => c.isPool === true).length}/${census.length} true, ` +
  `controls ${checks.controls.filter(c => c.isPool === false).length}/${NOT_POOLS.length} false`);
