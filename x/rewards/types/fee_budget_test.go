package types

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestCheckEstimatedFeeBudget(t *testing.T) {
	budget := sdk.NewCoins(sdk.NewInt64Coin("aarch", 100))
	tests := []struct {
		name string
		estimate *QueryEstimateTxFeesResponse
		ok bool
	}{
		{"exact budget", &QueryEstimateTxFeesResponse{EstimatedFee: sdk.NewCoins(sdk.NewInt64Coin("aarch", 100))}, true},
		{"below budget", &QueryEstimateTxFeesResponse{EstimatedFee: sdk.NewCoins(sdk.NewInt64Coin("aarch", 99))}, true},
		{"above budget", &QueryEstimateTxFeesResponse{EstimatedFee: sdk.NewCoins(sdk.NewInt64Coin("aarch", 101))}, false},
		{"unknown denomination", &QueryEstimateTxFeesResponse{EstimatedFee: sdk.NewCoins(sdk.NewInt64Coin("other", 1))}, false},
		{"empty estimate", &QueryEstimateTxFeesResponse{}, false},
		{"nil estimate", nil, false},
		{"uninitialized coin", &QueryEstimateTxFeesResponse{EstimatedFee: []sdk.Coin{{Denom: "aarch"}}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckEstimatedFeeBudget(tt.estimate, budget)
			if (err == nil) != tt.ok {
				t.Fatalf("unexpected budget check: %v", err)
			}
		})
	}
	if err := CheckEstimatedFeeBudget(tests[0].estimate, nil); err == nil {
		t.Fatal("empty budget accepted positive fee")
	}
}
