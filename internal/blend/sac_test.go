package blend

import "testing"

// These expected addresses are NOT computed by this package. They are the asset
// contracts that Blend pools themselves list as reserves, read off mainnet on 4
// November 2026 and recorded in
// docs/evidences/2026-11-04-blend-v2-pool-census/reserves.csv, where the census
// asked each contract for its own symbol(): "native" and "USDC". A derivation that
// reproduces addresses it did not produce is the test that matters; one that only
// agrees with itself would pass whatever the algorithm did.
const (
	sacNative = "CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA"
	sacUSDC   = "CCW67TSZV3SSS2HXMBQ5JFGCKJNXKZM7UQUWUZPUTHXSTZLEO7SJMI75"

	circleUSDCIssuer = "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"
)

func TestContractIDReproducesTheAddressesPoolsList(t *testing.T) {
	cases := []struct {
		name string
		ref  AssetRef
		want string
	}{
		{"native", AssetRef{Native: true}, sacNative},
		{"USDC by Circle", AssetRef{Code: "USDC", Issuer: circleUSDCIssuer}, sacUSDC},
	}
	for _, c := range cases {
		got, err := c.ref.ContractID(MainnetPassphrase)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: derived %s, pools list %s", c.name, got, c.want)
		}
	}
}

// The same code under a different issuer is a different asset and must not share
// an address, which is the reason nothing here matches on the ticker.
func TestSameCodeDifferentIssuerIsADifferentContract(t *testing.T) {
	a, _ := AssetRef{Code: "USDC", Issuer: circleUSDCIssuer}.ContractID(MainnetPassphrase)
	b, err := AssetRef{Code: "USDC", Issuer: "GBGRBCUB6L7LH4JQ6EPDP7REH2DDACMCUQI76M3P6DM52QWU2Z5LIEVW"}.ContractID(MainnetPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two issuers of one code derived the same contract")
	}
}

func TestPassphraseChangesTheAddress(t *testing.T) {
	m, _ := AssetRef{Native: true}.ContractID(MainnetPassphrase)
	n, err := AssetRef{Native: true}.ContractID("Test SDF Network ; September 2015")
	if err != nil {
		t.Fatal(err)
	}
	if m == n {
		t.Fatal("the network is part of the contract id")
	}
}

func TestAssetIndexLookup(t *testing.T) {
	idx, err := NewAssetIndex([]AssetRef{
		{Native: true},
		{Code: "USDC", Issuer: circleUSDCIssuer},
	})
	if err != nil {
		t.Fatal(err)
	}
	if idx.Len() != 2 {
		t.Fatalf("Len = %d", idx.Len())
	}
	if a, ok := idx.Lookup(sacUSDC); !ok || a.Code != "USDC" || a.Issuer != circleUSDCIssuer {
		t.Errorf("USDC reserve not matched: %v %v", a, ok)
	}
	if a, ok := idx.Lookup(sacNative); !ok || !a.Native {
		t.Errorf("native reserve not matched: %v %v", a, ok)
	}
	if _, ok := idx.Lookup("CDTKPWPLOURQA2SGTKTUQOWRCBZEORB4BWBOMJ3D3ZTQQSGE5F6JBQLV"); ok {
		t.Error("an address no asset derives to must not match")
	}
}

func TestBadAssetIsRefused(t *testing.T) {
	if _, err := (AssetRef{Code: "USDC", Issuer: "not an issuer"}).ContractID(MainnetPassphrase); err == nil {
		t.Fatal("want an error for an invalid issuer")
	}
	if _, err := NewAssetIndex([]AssetRef{{Code: "TOOLONGCODE123", Issuer: circleUSDCIssuer}}); err == nil {
		t.Fatal("want an error for a code longer than twelve characters")
	}
}
