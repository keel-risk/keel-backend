package blend

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// MainnetPassphrase is the network passphrase of Stellar mainnet. A contract id
// derived from an asset depends on it, so an id computed under another passphrase
// is a different, valid looking address that exists on no mainnet ledger.
const MainnetPassphrase = "Public Global Stellar Network ; September 2015"

// AssetRef is a classic Stellar asset the way Keel names it: a code and an issuer,
// or the native asset. It is never matched on the code alone, which is the rule
// CLAUDE.md gives for `configs/`: two issuers can share a ticker and only one of
// them is the asset Keel measures.
type AssetRef struct {
	Code   string
	Issuer string
	Native bool
}

// String renders CODE:ISSUER, or "native".
func (a AssetRef) String() string {
	if a.Native {
		return "native"
	}
	return a.Code + ":" + a.Issuer
}

// ContractID is the address of the Stellar Asset Contract of a classic asset.
//
// It is DETERMINISTIC: the SAC id is the hash of the network and the asset, so no
// lookup and no RPC call is needed and the answer exists whether or not the
// contract has ever been deployed. A reserve of a Blend pool names its asset by
// this address, which is why Keel's code and issuer have to be converted before
// the two can be joined.
func (a AssetRef) ContractID(passphrase string) (string, error) {
	var asset xdr.Asset
	if a.Native {
		asset = xdr.MustNewNativeAsset()
	} else {
		var err error
		asset, err = xdr.NewCreditAsset(a.Code, a.Issuer)
		if err != nil {
			return "", fmt.Errorf("blend: asset %s: %w", a, err)
		}
	}
	id, err := asset.ContractID(passphrase)
	if err != nil {
		return "", fmt.Errorf("blend: contract id of %s: %w", a, err)
	}
	return ContractString(xdr.ContractId(id)), nil
}

// AssetIndex answers "which Keel asset is this reserve?" for a contract address.
type AssetIndex struct {
	byContract map[string]AssetRef
}

// NewAssetIndex derives the mainnet contract address of every asset and indexes
// them. Two assets that derive the same address cannot happen for distinct assets,
// so a collision is reported as an error rather than silently keeping one.
func NewAssetIndex(assets []AssetRef) (*AssetIndex, error) {
	idx := &AssetIndex{byContract: make(map[string]AssetRef, len(assets))}
	for _, a := range assets {
		c, err := a.ContractID(MainnetPassphrase)
		if err != nil {
			return nil, err
		}
		if prev, dup := idx.byContract[c]; dup && prev != a {
			return nil, fmt.Errorf("blend: %s and %s derive the same contract %s", prev, a, c)
		}
		idx.byContract[c] = a
	}
	return idx, nil
}

// Lookup returns the Keel asset a reserve's contract address stands for.
func (i *AssetIndex) Lookup(contract string) (AssetRef, bool) {
	a, ok := i.byContract[contract]
	return a, ok
}

// Len is the number of indexed assets.
func (i *AssetIndex) Len() int { return len(i.byContract) }
