package keepers

import (
	"context"
	"fmt"

	liquidkeeper "github.com/cosmos/gaia/v29/x/liquid/keeper"

	sdkmath "cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

var _ stakingtypes.StakingHooks = liquidHooks{}

// liquidHooks wraps x/liquid staking hooks to isolate hook state updates.
type liquidHooks struct {
	liquidkeeper.Hooks
}

func newLiquidHooks(lk *liquidkeeper.Keeper) stakingtypes.StakingHooks {
	return liquidHooks{Hooks: lk.Hooks()}
}

func (h liquidHooks) BeforeValidatorSlashed(
	ctx context.Context,
	valAddr sdk.ValAddress,
	fraction sdkmath.LegacyDec,
) (err error) {
	cacheCtx, write := sdk.UnwrapSDKContext(ctx).CacheContext()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("liquid BeforeValidatorSlashed hook: %v", r)
		}
	}()

	if err = h.Hooks.BeforeValidatorSlashed(cacheCtx, valAddr, fraction); err != nil {
		return err
	}

	write()
	return nil
}
