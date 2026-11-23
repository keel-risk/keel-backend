package blend

import (
	"fmt"
	"math/big"

	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// ParseContractID turns a C... address into its 32 byte contract id.
func ParseContractID(c string) (xdr.ContractId, error) {
	raw, err := strkey.Decode(strkey.VersionByteContract, c)
	if err != nil {
		return xdr.ContractId{}, fmt.Errorf("blend: %q is not a contract address: %w", c, err)
	}
	var id xdr.ContractId
	copy(id[:], raw)
	return id, nil
}

// ContractString is the C... form of a contract id.
func ContractString(id xdr.ContractId) string {
	s, err := strkey.Encode(strkey.VersionByteContract, id[:])
	if err != nil {
		// Encode only fails on a wrong length and a ContractId is always 32 bytes.
		panic(fmt.Sprintf("blend: encoding a 32 byte contract id: %v", err))
	}
	return s
}

// addressArg is a contract address as a call argument.
func addressArg(contract string) (xdr.ScVal, error) {
	id, err := ParseContractID(contract)
	if err != nil {
		return xdr.ScVal{}, err
	}
	addr, err := xdr.NewScAddress(xdr.ScAddressTypeScAddressTypeContract, id)
	if err != nil {
		return xdr.ScVal{}, err
	}
	return xdr.NewScVal(xdr.ScValTypeScvAddress, addr)
}

// addressString renders a contract or account address. Any other address kind is
// an error rather than a guess, because a reserve asset or an oracle that is not
// one of the two would be a surprise worth stopping on.
func addressString(v xdr.ScVal) (string, error) {
	if v.Type != xdr.ScValTypeScvAddress || v.Address == nil {
		return "", fmt.Errorf("blend: expected an address, got %s", v.Type)
	}
	switch v.Address.Type {
	case xdr.ScAddressTypeScAddressTypeContract:
		if v.Address.ContractId == nil {
			return "", fmt.Errorf("blend: contract address without an id")
		}
		return ContractString(*v.Address.ContractId), nil
	case xdr.ScAddressTypeScAddressTypeAccount:
		if v.Address.AccountId == nil {
			return "", fmt.Errorf("blend: account address without an id")
		}
		return v.Address.AccountId.Address(), nil
	default:
		return "", fmt.Errorf("blend: unsupported address kind %s", v.Address.Type)
	}
}

// fields indexes a contract struct, which Soroban serialises as a map keyed by
// symbol. Lookup only: nothing here iterates the map, so rule 2 (sorted keys) has
// nothing to bite on.
type fields map[string]xdr.ScVal

func structFields(v xdr.ScVal) (fields, error) {
	if v.Type != xdr.ScValTypeScvMap || v.Map == nil || *v.Map == nil {
		return nil, fmt.Errorf("blend: expected a struct (map), got %s", v.Type)
	}
	out := make(fields, len(**v.Map))
	for _, e := range **v.Map {
		if e.Key.Type != xdr.ScValTypeScvSymbol || e.Key.Sym == nil {
			return nil, fmt.Errorf("blend: struct key is %s, not a symbol", e.Key.Type)
		}
		out[string(*e.Key.Sym)] = e.Val
	}
	return out, nil
}

func (f fields) get(name string) (xdr.ScVal, error) {
	v, ok := f[name]
	if !ok {
		return xdr.ScVal{}, fmt.Errorf("blend: struct has no field %q", name)
	}
	return v, nil
}

func (f fields) structField(name string) (fields, error) {
	v, err := f.get(name)
	if err != nil {
		return nil, err
	}
	s, err := structFields(v)
	if err != nil {
		return nil, fmt.Errorf("field %q: %w", name, err)
	}
	return s, nil
}

func (f fields) u32(name string) (uint32, error) {
	v, err := f.get(name)
	if err != nil {
		return 0, err
	}
	if v.Type != xdr.ScValTypeScvU32 || v.U32 == nil {
		return 0, fmt.Errorf("blend: field %q is %s, not u32", name, v.Type)
	}
	return uint32(*v.U32), nil
}

func (f fields) i128(name string) (*big.Int, error) {
	v, err := f.get(name)
	if err != nil {
		return nil, err
	}
	if v.Type != xdr.ScValTypeScvI128 || v.I128 == nil {
		return nil, fmt.Errorf("blend: field %q is %s, not i128", name, v.Type)
	}
	return int128(*v.I128), nil
}

func (f fields) boolean(name string) (bool, error) {
	v, err := f.get(name)
	if err != nil {
		return false, err
	}
	if v.Type != xdr.ScValTypeScvBool || v.B == nil {
		return false, fmt.Errorf("blend: field %q is %s, not bool", name, v.Type)
	}
	return *v.B, nil
}

func (f fields) address(name string) (string, error) {
	v, err := f.get(name)
	if err != nil {
		return "", err
	}
	s, err := addressString(v)
	if err != nil {
		return "", fmt.Errorf("field %q: %w", name, err)
	}
	return s, nil
}

// int128 reassembles a signed 128 bit integer: the high half is signed, the low
// half is not, and the value is hi * 2^64 + lo.
func int128(p xdr.Int128Parts) *big.Int {
	n := big.NewInt(int64(p.Hi))
	n.Lsh(n, 64)
	return n.Add(n, new(big.Int).SetUint64(uint64(p.Lo)))
}
