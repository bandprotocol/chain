// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package types

import (
	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/codec"
)

// NewLiquidValidator constructs a new LiquidValidator
func NewLiquidValidator(operator string) LiquidValidator {
	return LiquidValidator{
		OperatorAddress: operator,
		LiquidShares:    math.LegacyZeroDec(),
	}
}

func MustMarshalValidator(cdc codec.BinaryCodec, validator *LiquidValidator) []byte {
	return cdc.MustMarshal(validator)
}

// unmarshal from a store value
func UnmarshalValidator(cdc codec.BinaryCodec, value []byte) (v LiquidValidator, err error) {
	err = cdc.Unmarshal(value, &v)
	return v, err
}
