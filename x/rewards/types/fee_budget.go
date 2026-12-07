package types

import (
	"errors"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// CheckEstimatedFeeBudget compares the total returned by EstimateTxFees with
// an explicit per-denomination ceiling. The estimate already accounts for the
// contract flat fee when applicable; it must not be added again. An empty
// or unavailable estimate fails closed. This is a client-side preflight check,
// not an authorization, fee reservation, or guarantee of future execution.
func CheckEstimatedFeeBudget(estimate *QueryEstimateTxFeesResponse, budget sdk.Coins) error {
	if estimate == nil {
		return errors.New("missing fee estimate")
	}
	if len(estimate.EstimatedFee) == 0 {
		return errors.New("fee estimate is empty; cannot establish a fee bound")
	}
	for _, coin := range budget {
		if coin.Amount.IsNil() {
			return errors.New("uninitialized budget amount")
		}
	}
	for _, coin := range estimate.EstimatedFee {
		if coin.Amount.IsNil() {
			return errors.New("uninitialized estimated fee amount")
		}
	}
	if !budget.IsValid() {
		return errors.New("invalid fee budget")
	}
	fees := sdk.Coins(estimate.EstimatedFee)
	if !fees.IsValid() {
		return errors.New("invalid estimated fee")
	}
	for _, fee := range fees {
		if fee.Amount.GT(budget.AmountOf(fee.Denom)) {
			return fmt.Errorf("estimated fee exceeds budget for %s", fee.Denom)
		}
	}
	return nil
}
