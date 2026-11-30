package main

import (
	"testing"

	"github.com/Keel-Official/keel-backend/internal/blend"
)

// The asset contracts below are the ones pools list as reserves (see the header of
// internal/blend/sac_test.go): the native token and USDC. Keel monitors the first
// and does not monitor the second, because USDC is the QUOTE of every pair.
const (
	reserveNative = "CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA"
	reserveUSDC   = "CCW67TSZV3SSS2HXMBQ5JFGCKJNXKZM7UQUWUZPUTHXSTZLEO7SJMI75"
)

func TestParseKeelAssetsReadsNativeAndCreditBases(t *testing.T) {
	raw := []byte(`{"items":[
		{"asset":{"code":"XLM","type":"native"},"quote":{"code":"USDC","issuer":"GA5Z"}},
		{"asset":{"code":"AQUA","type":"credit_alphanum4","issuer":"GBNZILSTVQZ4R7IKQDGHYGY2QXL5QOFJYQMXPKWRRM5PAV7Y4M67AQUA"},"quote":{"code":"USDC"}}
	]}`)
	got, err := parseKeelAssets(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got[0].Native || got[1].Code != "AQUA" || got[1].Issuer != "GBNZILSTVQZ4R7IKQDGHYGY2QXL5QOFJYQMXPKWRRM5PAV7Y4M67AQUA" {
		t.Fatalf("got %+v", got)
	}
}

func TestParseKeelAssetsRefusesAnAssetWithNoIdentity(t *testing.T) {
	if _, err := parseKeelAssets([]byte(`{"items":[{"asset":{"code":"XYZ","type":"credit_alphanum4"}}]}`)); err == nil {
		t.Fatal("an asset with a code but no issuer must be refused, not matched on its ticker")
	}
}

// Worked by hand. Reserves: native with supply, USDC with supply, native with none.
// Keel indexes the native asset only. Expected: 3 rows in all, 2 with supply; one
// asset matched, with 2 rows in 2 pools of which 1 has supply; the USDC row with
// supply is the one nothing explains.
func TestMatchCoverageCountsWhatIsAndIsNotCovered(t *testing.T) {
	idx, err := blend.NewAssetIndex([]blend.AssetRef{{Native: true}})
	if err != nil {
		t.Fatal(err)
	}
	reserves := []seedReserve{
		{Pool: "CPOOL1", Asset: reserveNative, Symbol: "native", Supplied: "100.5"},
		{Pool: "CPOOL1", Asset: reserveUSDC, Symbol: "USDC", Supplied: "51000000"},
		{Pool: "CPOOL2", Asset: reserveNative, Symbol: "native", Supplied: "0"},
	}
	matched, unmatched, total, withSupply, err := matchCoverage(reserves, idx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || withSupply != 2 {
		t.Errorf("total/withSupply = %d/%d, want 3/2", total, withSupply)
	}
	if len(matched) != 1 || !matched[0].Asset.Native || matched[0].Reserves != 2 || matched[0].DistinctPools != 2 || matched[0].WithSupply != 1 {
		t.Errorf("matched = %+v", matched)
	}
	if len(unmatched) != 1 || unmatched["USDC"] != 1 {
		t.Errorf("unmatched = %v, want only USDC once", unmatched)
	}
}

func TestMatchCoverageRefusesAnUnreadableAmount(t *testing.T) {
	idx, _ := blend.NewAssetIndex([]blend.AssetRef{{Native: true}})
	if _, _, _, _, err := matchCoverage([]seedReserve{{Pool: "P", Asset: reserveNative, Supplied: "n/a"}}, idx); err == nil {
		t.Fatal("an amount that is not a number must be an error, not a zero")
	}
}
