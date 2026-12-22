package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"

	band "github.com/bandprotocol/chain/v3/app"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	feedstypes "github.com/bandprotocol/chain/v3/x/feeds/types"
	"github.com/bandprotocol/chain/v3/x/liquid/keeper"
	"github.com/bandprotocol/chain/v3/x/liquid/types"
	restaketypes "github.com/bandprotocol/chain/v3/x/restake/types"
)

// IntegrationTestSuite tests x/liquid against the other modules of BandChain, without mocks.
type IntegrationTestSuite struct {
	suite.Suite

	app       *band.BandApp
	ctx       sdk.Context
	msgServer types.MsgServer
	delegator sdk.AccAddress
	validator sdk.ValAddress
}

func TestIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}

// SetupTest prepares a delegator with 100 BAND delegated to a validator, with no liquid staking caps.
func (s *IntegrationTestSuite) SetupTest() {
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

func (s *IntegrationTestSuite) tokenize(amount int64) (sdk.Coin, error) {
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

func (s *IntegrationTestSuite) requirePower(expected int64) {
	power, err := s.app.RestakeKeeper.GetTotalPower(s.ctx, s.delegator)
	s.Require().NoError(err)
	s.Require().Equal(expected, power.Int64())
}

func (s *IntegrationTestSuite) TestTokenizeAndRedeem() {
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

func (s *IntegrationTestSuite) TestTokenizeLockedPower() {
	err := s.app.RestakeKeeper.SetLockedPower(s.ctx, s.delegator, feedstypes.ModuleName, math.NewInt(70_000_000))
	s.Require().NoError(err)

	_, err = s.tokenize(100_000_000)
	s.Require().ErrorIs(err, restaketypes.ErrUnableToUndelegate)
	_, err = s.tokenize(30_000_001)
	s.Require().ErrorIs(err, restaketypes.ErrUnableToUndelegate)
	_, err = s.tokenize(30_000_000)
	s.Require().NoError(err)
}

func (s *IntegrationTestSuite) TestTokenizeExceedsValidatorCap() {
	params := types.NewParams(math.LegacyOneDec(), math.LegacyNewDecWithPrec(50, 2))
	s.Require().NoError(s.app.LiquidKeeper.SetParams(s.ctx, params))

	_, err := s.tokenize(50_000_001)
	s.Require().ErrorIs(err, types.ErrValidatorLiquidStakingCapExceeded)
	_, err = s.tokenize(50_000_000)
	s.Require().NoError(err)
}

func (s *IntegrationTestSuite) TestSlash() {
	shareToken, err := s.tokenize(40_000_000)
	s.Require().NoError(err)

	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	consAddr, err := validator.GetConsAddr()
	s.Require().NoError(err)
	_, err = s.app.StakingKeeper.Slash(s.ctx, consAddr, s.ctx.BlockHeight(), 100, math.LegacyNewDecWithPrec(50, 2))
	s.Require().NoError(err)

	s.Require().Equal(int64(20_000_000), s.app.LiquidKeeper.GetTotalLiquidStakedTokens(s.ctx).Int64())

	res, err := s.msgServer.RedeemTokensForShares(s.ctx, &types.MsgRedeemTokensForShares{
		DelegatorAddress: s.delegator.String(),
		Amount:           shareToken,
	})
	s.Require().NoError(err)
	s.Require().Equal(int64(20_000_000), res.Amount.Amount.Int64())
}
