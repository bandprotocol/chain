package v3_2

import (
	"cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"

	"github.com/bandprotocol/chain/v3/app/upgrades"
	liquidtypes "github.com/bandprotocol/chain/v3/x/liquid/types"
)

// UpgradeName defines the on-chain upgrade name.
const UpgradeName = "v3_2"

var (
	// GlobalLiquidStakingCap is the maximum share of all bonded tokens that can be tokenized (25%).
	GlobalLiquidStakingCap = math.LegacyNewDecWithPrec(25, 2)
	// ValidatorLiquidStakingCap is the maximum share of a validator's delegations that can be tokenized.
	// It is 100% (no limit per validator), the same as Cosmos Hub. The global cap still applies.
	ValidatorLiquidStakingCap = math.LegacyOneDec()
)

// Upgrade bumps Cosmos SDK from v0.50 to v0.53 and adds the x/liquid module.
var Upgrade = upgrades.Upgrade{
	UpgradeName:          UpgradeName,
	CreateUpgradeHandler: CreateUpgradeHandler,
	StoreUpgrades: storetypes.StoreUpgrades{
		Added: []string{liquidtypes.StoreKey},
	},
}
