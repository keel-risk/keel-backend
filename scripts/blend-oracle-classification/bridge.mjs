import { createRequire } from 'module';
const require = createRequire('<path to keel-mcp>/package.json');
const { xdr, scValToNative, rpc, Address } = require('@stellar/stellar-sdk');
const server = new rpc.Server('https://mainnet.sorobanrpc.com');
const [wrapper, ...assets] = process.argv.slice(2);
for (const a of assets) {
  const key = xdr.ScVal.scvVec([xdr.ScVal.scvSymbol('BRIDGE'), xdr.ScVal.scvVec([xdr.ScVal.scvSymbol('Stellar'), new Address(a).toScVal()])]);
  for (const dur of ['persistent','instance','temporary']) {
    if (dur==='instance') continue;
    const lk = xdr.LedgerKey.contractData(new xdr.LedgerKeyContractData({ contract: new Address(wrapper).toScAddress(), key, durability: xdr.ContractDataDurability[dur]() }));
    const r = await server.getLedgerEntries(lk);
    if (r.entries.length) { console.log(wrapper.slice(0,8), a.slice(0,8), dur, JSON.stringify(scValToNative(r.entries[0].val.contractData().val()))); }
  }
}
