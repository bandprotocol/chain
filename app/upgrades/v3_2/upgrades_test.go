package v3_2_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	upgradetypes "cosmossdk.io/x/upgrade/types"

	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"

	band "github.com/bandprotocol/chain/v3/app"
	"github.com/bandprotocol/chain/v3/app/upgrades"
	"github.com/bandprotocol/chain/v3/app/upgrades/v3_2"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	liquidtypes "github.com/bandprotocol/chain/v3/x/liquid/types"
)

type UpgradeTestSuite struct {
	suite.Suite

	app *band.BandApp
	ctx sdk.Context
}

func TestKeeperTestSuite(t *testing.T) {
	suite.Run(t, new(UpgradeTestSuite))
}

func (s *UpgradeTestSuite) SetupTest() {
	bandtesting.SetCustomUpgrades([]upgrades.Upgrade{v3_2.Upgrade})

	dir := testutil.GetTempDir(s.T())
	s.app = bandtesting.SetupWithCustomHome(false, dir)
	s.ctx = s.app.BaseApp.NewUncachedContext(false, cmtproto.Header{})

	_, err := s.app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: s.app.LastBlockHeight() + 1})
	s.Require().NoError(err)
	_, err = s.app.Commit()
	s.Require().NoError(err)
}

// removeLiquidState restores the state from before the upgrade, where x/liquid does not exist.
func (s *UpgradeTestSuite) removeLiquidState() {
	store := s.ctx.KVStore(s.app.GetKey(liquidtypes.StoreKey))
	iterator := store.Iterator(nil, nil)
	keys := [][]byte{}
	for ; iterator.Valid(); iterator.Next() {
		keys = append(keys, iterator.Key())
	}
	s.Require().NoError(iterator.Close())
	for _, key := range keys {
		store.Delete(key)
	}

	s.ctx.KVStore(s.app.GetKey(upgradetypes.StoreKey)).
		Delete(append([]byte{upgradetypes.VersionMapByte}, []byte(liquidtypes.ModuleName)...))
}

// TestUpgrade ensures the upgrade handler runs without error.
func (s *UpgradeTestSuite) TestUpgrade() {
	s.removeLiquidState()

	validators, err := s.app.AppKeepers.StakingKeeper.GetAllValidators(s.ctx)
	s.Require().NoError(err)
	s.Require().NotEmpty(validators)
	for _, validator := range validators {
		valAddr, err := sdk.ValAddressFromBech32(validator.GetOperator())
		s.Require().NoError(err)
		_, err = s.app.AppKeepers.LiquidKeeper.GetLiquidValidator(s.ctx, valAddr)
		s.Require().ErrorIs(err, liquidtypes.ErrNoValidatorFound)
	}

	upgradeHeight := int64(2)
	plan := upgradetypes.Plan{Name: v3_2.UpgradeName, Height: upgradeHeight}
	err = s.app.AppKeepers.UpgradeKeeper.ScheduleUpgrade(s.ctx, plan)
	s.Require().NoError(err)
	_, err = s.app.AppKeepers.UpgradeKeeper.GetUpgradePlan(s.ctx)
	s.Require().NoError(err)

	s.ctx = s.ctx.WithBlockHeight(upgradeHeight)
	_, err = s.app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: upgradeHeight})
	s.Require().NoError(err)

	// the plan is cleared once the handler has run
	_, err = s.app.AppKeepers.UpgradeKeeper.GetUpgradePlan(s.ctx)
	s.Require().ErrorIs(err, upgradetypes.ErrNoUpgradePlanFound)

	// unordered transactions stay disabled
	s.Require().False(s.app.AppKeepers.AccountKeeper.UnorderedTransactionsEnabled())

	// x/liquid is initialized with the caps and a record for every existing validator
	vm, err := s.app.AppKeepers.UpgradeKeeper.GetModuleVersionMap(s.ctx)
	s.Require().NoError(err)
	s.Require().Contains(vm, liquidtypes.ModuleName)

	params, err := s.app.AppKeepers.LiquidKeeper.GetParams(s.ctx)
	s.Require().NoError(err)
	s.Require().Equal(v3_2.GlobalLiquidStakingCap, params.GlobalLiquidStakingCap)
	s.Require().Equal(v3_2.ValidatorLiquidStakingCap, params.ValidatorLiquidStakingCap)

	s.Require().True(s.app.AppKeepers.LiquidKeeper.GetTotalLiquidStakedTokens(s.ctx).IsZero())
	for _, validator := range validators {
		valAddr, err := sdk.ValAddressFromBech32(validator.GetOperator())
		s.Require().NoError(err)
		record, err := s.app.AppKeepers.LiquidKeeper.GetLiquidValidator(s.ctx, valAddr)
		s.Require().NoError(err)
		s.Require().True(record.LiquidShares.IsZero())
	}
}
