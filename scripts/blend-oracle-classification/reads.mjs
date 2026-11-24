import { createRequire } from 'module';
import fs from 'fs';
const require = createRequire('<path to keel-mcp>/package.json');
const { xdr, scValToNative, nativeToScVal, rpc, Contract, TransactionBuilder, Account, Networks, BASE_FEE, Address } = require('@stellar/stellar-sdk');
const server = new rpc.Server('https://mainnet.sorobanrpc.com');
const src = new Account('GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7', '0');
const asset = (s) => { const [k,v]=s.split(':'); return xdr.ScVal.scvVec([xdr.ScVal.scvSymbol(k), k==='Stellar'? new Address(v).toScVal(): xdr.ScVal.scvSymbol(v)]); };
async function call(id, fn, ...args) {
  const tx = new TransactionBuilder(src, { fee: BASE_FEE, networkPassphrase: Networks.PUBLIC }).addOperation(new Contract(id).call(fn, ...args)).setTimeout(30).build();
  const s = await server.simulateTransaction(tx);
  if (s.error) return { err: String(s.error).split('\n')[0].slice(0,160), ledger: s.latestLedger };
  return { v: scValToNative(s.result.retval), ledger: s.latestLedger };
}
const j = (x)=>JSON.stringify(x,(k,v)=>typeof v==='bigint'?v.toString():v);
const jobs = JSON.parse(fs.readFileSync(process.argv[2]));
for (const [label, oracle, a, n] of jobs) {
  const lp = await call(oracle, 'lastprice', asset(a));
  let hist = null;
  if (n) { hist = await call(oracle, 'prices', asset(a), nativeToScVal(n, {type:'u32'})); }
  let cad = null;
  if (hist && hist.v) { const ts = hist.v.map(x=>Number(x.timestamp)); const ms = ts.some(t=>t>1e11); const t2 = ts.map(t=>ms?t/1000:t); const d=[]; for (let i=0;i+1<t2.length;i++) d.push(t2[i]-t2[i+1]); cad = {n:t2.length, newest:t2[0], oldest:t2[t2.length-1], deltas_s: d}; }
  console.log(j({label, oracle: oracle.slice(0,8), asked: a.replace(/(:C\w{7})\w+/, '$1'), lastprice: lp.v ?? lp.err, ledger: lp.ledger, cad}));
}
