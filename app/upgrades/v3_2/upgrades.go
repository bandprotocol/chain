package v3_2

import (
	"context"

	upgradetypes "cosmossdk.io/x/upgrade/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"

	"github.com/bandprotocol/chain/v3/app/keepers"
	liquidtypes "github.com/bandprotocol/chain/v3/x/liquid/types"
)

func CreateUpgradeHandler(
	mm *module.Manager,
	configurator module.Configurator,
	keepers *keepers.AppKeepers,
) upgradetypes.UpgradeHandler {
	return func(c context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		ctx := sdk.UnwrapSDKContext(c)

		// This also runs InitGenesis of x/liquid, as it is a new module.
		vm, err := mm.RunMigrations(ctx, configurator, fromVM)
		if err != nil {
			return nil, err
		}

		if err := initLiquid(ctx, keepers); err != nil {
			return nil, err
		}

		return vm, nil
	}
}

// initLiquid sets the liquid staking caps and creates a liquid validator record for every existing validator.
// The records are normally created by the AfterValidatorCreated hook, which has never run for these validators.
func initLiquid(ctx sdk.Context, keepers *keepers.AppKeepers) error {
	params := liquidtypes.NewParams(GlobalLiquidStakingCap, ValidatorLiquidStakingCap)
	if err := params.Validate(); err != nil {
		return err
	}
	if err := keepers.LiquidKeeper.SetParams(ctx, params); err != nil {
		return err
	}

	validators, err := keepers.StakingKeeper.GetAllValidators(ctx)
	if err != nil {
		return err
	}

	for _, validator := range validators {
		record := liquidtypes.NewLiquidValidator(validator.GetOperator())
		if err := keepers.LiquidKeeper.SetLiquidValidator(ctx, record); err != nil {
			return err
		}
	}

	return nil
}
