package v3_2

import (
	liquidtypes "github.com/cosmos/gaia/v29/x/liquid/types"

	"cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"

	"github.com/bandprotocol/chain/v3/app/upgrades"
)

// UpgradeName defines the on-chain upgrade name.
const UpgradeName = "v3_2"

var (
	// GlobalLiquidStakingCap is the maximum share of all bonded tokens that can be tokenized (25%).
	GlobalLiquidStakingCap = math.LegacyNewDecWithPrec(25, 2)
	// ValidatorLiquidStakingCap is the maximum share of a validator's delegations that can be tokenized (90%).
	// Keep it below 100%, so that every validator keeps some delegations that are not tokenized.
	ValidatorLiquidStakingCap = math.LegacyNewDecWithPrec(90, 2)
)

// Upgrade bumps Cosmos SDK from v0.50 to v0.53 and adds the x/liquid module.
var Upgrade = upgrades.Upgrade{
	UpgradeName:          UpgradeName,
	CreateUpgradeHandler: CreateUpgradeHandler,
	StoreUpgrades: storetypes.StoreUpgrades{
		Added: []string{liquidtypes.StoreKey},
	},
}
