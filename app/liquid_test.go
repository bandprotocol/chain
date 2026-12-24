package band_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/cosmos/gaia/v29/x/liquid/keeper"
	"github.com/cosmos/gaia/v29/x/liquid/types"

	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/auth/vesting"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"

	band "github.com/bandprotocol/chain/v3/app"
	"github.com/bandprotocol/chain/v3/app/upgrades/v3_2"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	feedstypes "github.com/bandprotocol/chain/v3/x/feeds/types"
	restaketypes "github.com/bandprotocol/chain/v3/x/restake/types"
)

// LiquidTestSuite tests x/liquid against the other modules of BandChain, without mocks.
type LiquidTestSuite struct {
	suite.Suite

	app       *band.BandApp
	ctx       sdk.Context
	msgServer types.MsgServer
	delegator sdk.AccAddress
	validator sdk.ValAddress
}

func TestLiquidTestSuite(t *testing.T) {
	suite.Run(t, new(LiquidTestSuite))
}

// SetupTest prepares a delegator with 100 BAND delegated to a validator, with no liquid staking caps.
func (s *LiquidTestSuite) SetupTest() {
	s.app = bandtesting.SetupWithCustomHome(false, testutil.GetTempDir(s.T()))
	_, err := s.app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: s.app.LastBlockHeight() + 1})
	s.Require().NoError(err)
	_, err = s.app.Commit()
	s.Require().NoError(err)

	// x/restake only checks the locked power within a transaction, which is detected by TxBytes.
	s.ctx = s.app.BaseApp.NewUncachedContext(false, cmtproto.Header{Height: 2}).WithTxBytes([]byte("tx"))
	s.msgServer = keeper.NewMsgServerImpl(s.app.LiquidKeeper)
	s.validator = bandtesting.Validators[0].ValAddress

	delegations, err := s.app.StakingKeeper.GetValidatorDelegations(s.ctx, s.validator)
	s.Require().NoError(err)
	s.Require().Len(delegations, 1)
	s.delegator = sdk.MustAccAddressFromBech32(delegations[0].DelegatorAddress)

	// The testing genesis has a single share for all tokens, so change it to one share per token.
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	validator.DelegatorShares = math.LegacyNewDecFromInt(validator.Tokens)
	s.Require().NoError(s.app.StakingKeeper.SetValidator(s.ctx, validator))
	delegations[0].Shares = validator.DelegatorShares
	s.Require().NoError(s.app.StakingKeeper.SetDelegation(s.ctx, delegations[0]))

	s.Require().NoError(s.app.LiquidKeeper.SetParams(s.ctx, types.DefaultParams()))
}

func (s *LiquidTestSuite) tokenize(amount int64) (sdk.Coin, error) {
	// a failed transaction must not change the state
	ctx, write := s.ctx.CacheContext()
	res, err := s.msgServer.TokenizeShares(ctx, &types.MsgTokenizeShares{
		DelegatorAddress:    s.delegator.String(),
		ValidatorAddress:    s.validator.String(),
		Amount:              sdk.NewInt64Coin("uband", amount),
		TokenizedShareOwner: s.delegator.String(),
	})
	if err != nil {
		return sdk.Coin{}, err
	}
	write()
	return res.Amount, nil
}

func (s *LiquidTestSuite) requirePower(expected int64) {
	power, err := s.app.RestakeKeeper.GetTotalPower(s.ctx, s.delegator)
	s.Require().NoError(err)
	s.Require().Equal(expected, power.Int64())
}

func (s *LiquidTestSuite) slash(fraction math.LegacyDec) {
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	consAddr, err := validator.GetConsAddr()
	s.Require().NoError(err)
	_, err = s.app.StakingKeeper.Slash(s.ctx, consAddr, s.ctx.BlockHeight(), 100, fraction)
	s.Require().NoError(err)
}

// allocateRewards gives staking rewards to the validator and moves to the next block.
func (s *LiquidTestSuite) allocateRewards(amount int64) {
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	rewards := sdk.NewDecCoins(sdk.NewInt64DecCoin("uband", amount))
	s.Require().NoError(s.app.DistrKeeper.AllocateTokensToValidator(s.ctx, validator, rewards))
	s.ctx = s.ctx.WithBlockHeight(s.ctx.BlockHeight() + 1)
}

func (s *LiquidTestSuite) TestTokenizeAndRedeem() {
	s.requirePower(100_000_000)

	shareToken, err := s.tokenize(40_000_000)
	s.Require().NoError(err)
	s.Require().Equal(int64(40_000_000), shareToken.Amount.Int64())
	s.requirePower(60_000_000)

	_, err = s.msgServer.RedeemTokensForShares(s.ctx, &types.MsgRedeemTokensForShares{
		DelegatorAddress: s.delegator.String(),
		Amount:           shareToken,
	})
	s.Require().NoError(err)
	s.requirePower(100_000_000)

	// share tokens must be burned, not sent to the community pool
	s.Require().True(s.app.BankKeeper.GetSupply(s.ctx, shareToken.Denom).IsZero())
	s.Require().True(s.app.LiquidKeeper.GetTotalLiquidStakedTokens(s.ctx).IsZero())
}

func (s *LiquidTestSuite) TestTokenizeLockedPower() {
	err := s.app.RestakeKeeper.SetLockedPower(s.ctx, s.delegator, feedstypes.ModuleName, math.NewInt(70_000_000))
	s.Require().NoError(err)

	_, err = s.tokenize(100_000_000)
	s.Require().ErrorIs(err, restaketypes.ErrUnableToUndelegate)
	_, err = s.tokenize(30_000_001)
	s.Require().ErrorIs(err, restaketypes.ErrUnableToUndelegate)
	_, err = s.tokenize(30_000_000)
	s.Require().NoError(err)
}

func (s *LiquidTestSuite) TestTokenizeExceedsValidatorCap() {
	params := types.NewParams(math.LegacyOneDec(), math.LegacyNewDecWithPrec(50, 2))
	s.Require().NoError(s.app.LiquidKeeper.SetParams(s.ctx, params))

	_, err := s.tokenize(50_000_001)
	s.Require().ErrorIs(err, types.ErrValidatorLiquidStakingCapExceeded)
	_, err = s.tokenize(50_000_000)
	s.Require().NoError(err)
}

// TestTokenizeSoleDelegatorAfterSlash checks the caps of the v3_2 upgrade with a slashed validator that has a
// single delegator. Some delegations must stay on the validator, so that its exchange rate is not reset.
func (s *LiquidTestSuite) TestTokenizeSoleDelegatorAfterSlash() {
	params := types.NewParams(math.LegacyOneDec(), v3_2.ValidatorLiquidStakingCap)
	s.Require().NoError(s.app.LiquidKeeper.SetParams(s.ctx, params))
	s.slash(math.LegacyNewDecWithPrec(5, 2))

	_, err := s.tokenize(95_000_000)
	s.Require().ErrorIs(err, types.ErrValidatorLiquidStakingCapExceeded)
	_, err = s.tokenize(94_999_999)
	s.Require().ErrorIs(err, types.ErrValidatorLiquidStakingCapExceeded)

	shareToken, err := s.tokenize(85_000_000)
	s.Require().NoError(err)

	// the share tokens are backed by the delegation of the record, apart from rounding
	record, err := s.app.LiquidKeeper.GetTokenizeShareRecordByDenom(s.ctx, shareToken.Denom)
	s.Require().NoError(err)
	delegation, err := s.app.StakingKeeper.GetDelegation(s.ctx, record.GetModuleAddress(), s.validator)
	s.Require().NoError(err)
	s.Require().InDelta(delegation.Shares.TruncateInt64(), shareToken.Amount.Int64(), 10)
}

// TestVestingAccountAtRecordAddress checks that locked coins of a vesting account, which exists at the address of a
// record before the record is created, block neither the rewards nor the redemption of the record.
func (s *LiquidTestSuite) TestVestingAccountAtRecordAddress() {
	// an amount of uband above the stake of the record, and a denom that is never delegated
	locked := sdk.NewCoins(sdk.NewInt64Coin("other", 10), sdk.NewInt64Coin("uband", 50_000_000))
	rewards := sdk.NewCoins(sdk.NewInt64Coin("uband", 20_000_000))
	creator := bandtesting.Alice.Address
	s.Require().NoError(s.app.BankKeeper.MintCoins(s.ctx, minttypes.ModuleName, locked.Add(rewards...)))
	s.Require().NoError(s.app.BankKeeper.SendCoinsFromModuleToAccount(s.ctx, minttypes.ModuleName, creator, locked))
	s.Require().NoError(
		s.app.BankKeeper.SendCoinsFromModuleToModule(s.ctx, minttypes.ModuleName, distrtypes.ModuleName, rewards),
	)

	// use the SDK msg server, as the one of the app does not allow this recipient
	recordAddr := types.TokenizeShareRecord{ModuleAccount: types.TokenizeShareModuleAccountPrefix + "1"}.GetModuleAddress()
	_, err := vesting.NewMsgServerImpl(s.app.AccountKeeper, s.app.BankKeeper).CreatePermanentLockedAccount(
		s.ctx,
		vestingtypes.NewMsgCreatePermanentLockedAccount(creator, recordAddr, locked),
	)
	s.Require().NoError(err)

	shareToken, err := s.tokenize(40_000_000)
	s.Require().NoError(err)
	record, err := s.app.LiquidKeeper.GetTokenizeShareRecordByDenom(s.ctx, shareToken.Denom)
	s.Require().NoError(err)
	s.Require().Equal(recordAddr, record.GetModuleAddress())

	s.allocateRewards(10_000_000)
	before := s.app.BankKeeper.GetBalance(s.ctx, s.delegator, "uband")
	_, err = s.msgServer.WithdrawTokenizeShareRecordReward(s.ctx, &types.MsgWithdrawTokenizeShareRecordReward{
		OwnerAddress: s.delegator.String(),
		RecordId:     record.Id,
	})
	s.Require().NoError(err)
	s.Require().True(s.app.BankKeeper.GetBalance(s.ctx, s.delegator, "uband").Amount.GT(before.Amount))

	s.allocateRewards(10_000_000)
	_, err = s.msgServer.RedeemTokensForShares(s.ctx, &types.MsgRedeemTokensForShares{
		DelegatorAddress: s.delegator.String(),
		Amount:           shareToken,
	})
	s.Require().NoError(err)
	s.requirePower(100_000_000)
	s.Require().Empty(s.app.LiquidKeeper.GetAllTokenizeShareRecords(s.ctx))

	// the coins that are still locked stay in the account
	s.Require().Equal(int64(10), s.app.BankKeeper.GetBalance(s.ctx, recordAddr, "other").Amount.Int64())
}

func (s *LiquidTestSuite) TestSlash() {
	shareToken, err := s.tokenize(40_000_000)
	s.Require().NoError(err)

	s.slash(math.LegacyNewDecWithPrec(50, 2))

	s.Require().Equal(int64(20_000_000), s.app.LiquidKeeper.GetTotalLiquidStakedTokens(s.ctx).Int64())

	res, err := s.msgServer.RedeemTokensForShares(s.ctx, &types.MsgRedeemTokensForShares{
		DelegatorAddress: s.delegator.String(),
		Amount:           shareToken,
	})
	s.Require().NoError(err)
	s.Require().Equal(int64(20_000_000), res.Amount.Amount.Int64())
}
