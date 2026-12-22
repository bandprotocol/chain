// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// BeginBlocker removes expired tokenize share locks
func (k *Keeper) BeginBlocker(ctx context.Context) error {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	_, err := k.RemoveExpiredTokenizeShareLocks(ctx, sdkCtx.BlockTime())
	return err
}
