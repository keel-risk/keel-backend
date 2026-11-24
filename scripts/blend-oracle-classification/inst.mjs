import { createRequire } from 'module';
const require = createRequire('<path to keel-mcp>/package.json');
const { xdr, scValToNative, rpc, Address } = require('@stellar/stellar-sdk');
const server = new rpc.Server('https://mainnet.sorobanrpc.com');
const bi = (k,v)=> typeof v==='bigint'? v.toString(): v instanceof Uint8Array||Buffer.isBuffer(v)? Buffer.from(v).toString('hex'): v;
for (const id of process.argv.slice(2)) {
  const key = xdr.LedgerKey.contractData(new xdr.LedgerKeyContractData({
    contract: new Address(id).toScAddress(), key: xdr.ScVal.scvLedgerKeyContractInstance(), durability: xdr.ContractDataDurability.persistent() }));
  const r = await server.getLedgerEntries(key);
  const e = r.entries[0];
  const inst = e.val.contractData().val().instance();
  const exe = inst.executable();
  console.log('== ' + id, 'ledger', r.latestLedger, 'lastModified', e.lastModifiedLedgerSeq);
  console.log('wasm', exe.switch().name, exe.wasmHash ? Buffer.from(exe.wasmHash()).toString('hex') : '');
  const st = inst.storage() || [];
  for (const m of st) console.log(JSON.stringify(scValToNative(m.key()), bi), '=>', JSON.stringify(scValToNative(m.val()), bi));
}
