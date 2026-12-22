// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package types

import "cosmossdk.io/math"

func NewGenesisState(
	params Params,
	tsr []TokenizeShareRecord,
	recordID uint64,
	liquidStakeTokens math.Int,
	locks []TokenizeShareLock,
) *GenesisState {
	return &GenesisState{
		Params:                    params,
		TokenizeShareRecords:      tsr,
		LastTokenizeShareRecordId: recordID,
		TotalLiquidStakedTokens:   liquidStakeTokens,
		TokenizeShareLocks:        locks,
	}
}

func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params: DefaultParams(),
	}
}

func ValidateGenesis(gs *GenesisState) error {
	return gs.Params.Validate()
}
