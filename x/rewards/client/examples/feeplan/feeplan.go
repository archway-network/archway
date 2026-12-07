// Package feeplan demonstrates an evidence-oriented, read-only contract fee estimate.
package feeplan

import (
	"context"
	"errors"
	"strconv"
	"time"

	rewardstypes "github.com/archway-network/archway/x/rewards/types"
)

type Coin struct {
	Denom string `json:"denom"`
	Amount string `json:"amount"`
}

type Record struct {
	ChainID string `json:"expected_chain_id"`
	Contract string `json:"contract"`
	GasLimit string `json:"gas_limit"`
	Query string `json:"query"`
	ObservedAt time.Time `json:"observed_at"`
	GasUnitPrice *Coin `json:"gas_unit_price,omitempty"`
	EstimatedFee []Coin `json:"estimated_fee,omitempty"`
	Error string `json:"error,omitempty"`
	HeightKnown bool `json:"height_known"`
}

// Plan uses the actual EstimateTxFees response. The chain ID is caller supplied,
// not independently verified; no query height is guaranteed by this response.
// The estimated fee already considers the contract flat fee, when applicable.
func Plan(ctx context.Context, chainID, contract string, gas uint64,
	estimate func(context.Context, *rewardstypes.QueryEstimateTxFeesRequest) (*rewardstypes.QueryEstimateTxFeesResponse, error),
) (Record, error) {
	r := Record{ChainID: chainID, Contract: contract, GasLimit: strconv.FormatUint(gas,10), Query:"EstimateTxFees"}
	if chainID == "" || contract == "" || gas == 0 || estimate == nil {
		return r, errors.New("chain, contract, positive gas and estimate reader required")
	}
	response, err := estimate(ctx, &rewardstypes.QueryEstimateTxFeesRequest{GasLimit:gas, ContractAddress:contract})
	r.ObservedAt = time.Now().UTC()
	if err != nil { r.Error = "estimate query failed"; return r, err }
	if response == nil { r.Error = "empty estimate response"; return r, errors.New(r.Error) }
	r.GasUnitPrice = &Coin{Denom:response.GasUnitPrice.Denom, Amount:response.GasUnitPrice.Amount.String()}
	r.EstimatedFee = make([]Coin,0,len(response.EstimatedFee))
	for _, coin := range response.EstimatedFee {
		r.EstimatedFee = append(r.EstimatedFee,Coin{Denom:coin.Denom, Amount:coin.Amount.String()})
	}
	return r,nil
}
