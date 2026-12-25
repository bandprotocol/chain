package emitter_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	abci "github.com/cometbft/cometbft/abci/types"

	liquidtypes "github.com/cosmos/gaia/v29/x/liquid/types"

	"cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	band "github.com/bandprotocol/chain/v3/app"
	"github.com/bandprotocol/chain/v3/hooks/common"
	"github.com/bandprotocol/chain/v3/hooks/emitter"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	"github.com/bandprotocol/chain/v3/testing/testdata"
	oracletypes "github.com/bandprotocol/chain/v3/x/oracle/types"
	tunneltypes "github.com/bandprotocol/chain/v3/x/tunnel/types"
)

// EmitterTestSuite tests the messages that the emitter publishes, using the real modules of BandChain.
type EmitterTestSuite struct {
	suite.Suite

	app       *band.BandApp
	ctx       sdk.Context
	hook      *emitter.Hook
	delegator sdk.AccAddress
	validator sdk.ValAddress
}

func TestEmitterTestSuite(t *testing.T) {
	suite.Run(t, new(EmitterTestSuite))
}

func (s *EmitterTestSuite) SetupTest() {
	s.app = bandtesting.SetupWithCustomHome(false, testutil.GetTempDir(s.T()))
	_, err := s.app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: s.app.LastBlockHeight() + 1})
	s.Require().NoError(err)
	_, err = s.app.Commit()
	s.Require().NoError(err)
	s.ctx = s.app.NewUncachedContext(false, s.app.NewContext(true).BlockHeader()).WithTxBytes([]byte("tx"))

	s.hook = emitter.NewHook(
		s.app.AppCodec(),
		s.app.GetTxConfig(),
		s.app.AccountKeeper,
		s.app.BankKeeper,
		s.app.StakingKeeper,
		s.app.MintKeeper,
		s.app.DistrKeeper,
		s.app.GovKeeper,
		s.app.OracleKeeper,
		s.app.RestakeKeeper,
		s.app.FeedsKeeper,
		s.app.TSSKeeper,
		s.app.BandtssKeeper,
		s.app.TunnelKeeper,
		s.app.ICAHostKeeper,
		s.app.IBCKeeper.ClientKeeper,
		s.app.IBCKeeper.ConnectionKeeper,
		s.app.IBCKeeper.ChannelKeeper,
		"test@localhost:9092",
		false,
	)

	s.validator = bandtesting.Validators[0].ValAddress
	delegations, err := s.app.StakingKeeper.GetValidatorDelegations(s.ctx, s.validator)
	s.Require().NoError(err)
	s.Require().Len(delegations, 1)
	s.delegator = sdk.MustAccAddressFromBech32(delegations[0].DelegatorAddress)

	// the testing genesis has a single share for all tokens, so change it to one share per token
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	validator.DelegatorShares = math.LegacyNewDecFromInt(validator.Tokens)
	s.Require().NoError(s.app.StakingKeeper.SetValidator(s.ctx, validator))
	delegations[0].Shares = validator.DelegatorShares
	s.Require().NoError(s.app.StakingKeeper.SetDelegation(s.ctx, delegations[0]))
	s.Require().NoError(s.app.LiquidKeeper.SetParams(s.ctx, liquidtypes.DefaultParams()))
}

// execute runs the message like a transaction or a proposal does, and returns its events.
func (s *EmitterTestSuite) execute(msg sdk.Msg) []abci.Event {
	res, err := s.app.MsgServiceRouter().Handler(msg)(s.ctx, msg)
	s.Require().NoError(err)
	return res.Events
}

func find(msgs []common.Message, key string) []common.JsDict {
	var values []common.JsDict
	for _, msg := range msgs {
		if msg.Key == key {
			values = append(values, msg.Value)
		}
	}
	return values
}

// requireDelegations checks that the published delegations are the same as the ones on the chain.
func (s *EmitterTestSuite) requireDelegations(msgs []common.Message, delegators ...sdk.AccAddress) {
	published := make(map[string]string)
	for _, value := range find(msgs, "SET_DELEGATION") {
		s.Require().Equal(s.validator, value["operator_address"])
		published[value["delegator_address"].(sdk.AccAddress).String()] = value["shares"].(string)
	}
	for _, value := range find(msgs, "REMOVE_DELEGATION") {
		published[value["delegator_address"].(sdk.AccAddress).String()] = ""
	}

	expected := make(map[string]string)
	for _, delegator := range delegators {
		expected[delegator.String()] = ""
		if delegation, err := s.app.StakingKeeper.GetDelegation(s.ctx, delegator, s.validator); err == nil {
			expected[delegator.String()] = delegation.Shares.String()
		}
	}
	s.Require().Equal(expected, published)

	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	updates := find(msgs, "UPDATE_VALIDATOR")
	s.Require().NotEmpty(updates)
	s.Require().Equal(validator.Tokens.Uint64(), updates[len(updates)-1]["tokens"])
	s.Require().Equal(validator.DelegatorShares.String(), updates[len(updates)-1]["delegator_shares"])
}

func (s *EmitterTestSuite) TestOracleChangesByGovernance() {
	gov := authtypes.NewModuleAddress(govtypes.ModuleName)
	owner := bandtesting.Owner.Address
	coins := sdk.NewCoins(sdk.NewInt64Coin("uband", 1))

	msgs := s.hook.HandleTestEndBlockEvents(s.ctx, s.execute(oracletypes.NewMsgCreateDataSource(
		"ds", "description", []byte("executable"), coins, bandtesting.Treasury.Address, owner, gov,
	)))
	s.Require().Len(find(msgs, "NEW_DATA_SOURCE"), 1)
	created := find(msgs, "NEW_DATA_SOURCE")[0]
	id := created["id"].(oracletypes.DataSourceID)
	s.Require().Equal(s.app.OracleKeeper.GetDataSourceCount(s.ctx), uint64(id))
	s.Require().Equal("ds", created["name"])
	s.Require().Equal([]byte("executable"), created["executable"])
	s.Require().Nil(created["tx_hash"])

	msgs = s.hook.HandleTestEndBlockEvents(s.ctx, s.execute(oracletypes.NewMsgEditDataSource(
		id, "ds2", "description", []byte("executable2"), coins, bandtesting.Treasury.Address, owner, gov,
	)))
	s.Require().Len(find(msgs, "SET_DATA_SOURCE"), 1)
	s.Require().Equal("ds2", find(msgs, "SET_DATA_SOURCE")[0]["name"])

	msgs = s.hook.HandleTestEndBlockEvents(s.ctx, s.execute(oracletypes.NewMsgCreateOracleScript(
		"os", "description", "schema", "url", testdata.WasmExtra1, owner, gov,
	)))
	s.Require().Len(find(msgs, "SET_ORACLE_SCRIPT"), 1)
	script := find(msgs, "SET_ORACLE_SCRIPT")[0]
	s.Require().Equal(s.app.OracleKeeper.GetOracleScriptCount(s.ctx), uint64(script["id"].(oracletypes.OracleScriptID)))
	s.Require().Equal("os", script["name"])
	s.Require().Nil(script["tx_hash"])

	msgs = s.hook.HandleTestEndBlockEvents(s.ctx, s.execute(oracletypes.NewMsgEditOracleScript(
		script["id"].(oracletypes.OracleScriptID),
		"os2", "description", "schema", "url", testdata.WasmExtra2, owner, gov,
	)))
	s.Require().Len(find(msgs, "SET_ORACLE_SCRIPT"), 1)
	s.Require().Equal("os2", find(msgs, "SET_ORACLE_SCRIPT")[0]["name"])
}

func (s *EmitterTestSuite) TestCancelUnbondingDelegation() {
	s.ctx = s.ctx.WithBlockHeight(10)
	undelegate := stakingtypes.NewMsgUndelegate(
		s.delegator.String(), s.validator.String(), sdk.NewInt64Coin("uband", 10_000_000),
	)
	s.execute(undelegate)

	// cancel a part of the unbonding, then the rest of it
	cancel := stakingtypes.NewMsgCancelUnbondingDelegation(
		s.delegator.String(), s.validator.String(), s.ctx.BlockHeight(), sdk.NewInt64Coin("uband", 4_000_000),
	)
	detail, msgs := s.hook.HandleTestMsg(s.ctx, cancel, s.execute(cancel))
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	s.Require().Equal(cancel.Amount, detail["amount"])
	s.Require().Equal(cancel.CreationHeight, detail["creation_height"])
	s.Require().Equal(validator.Description.Moniker, detail["moniker"])
	s.Require().Equal(validator.Description.Identity, detail["identity"])
	s.requireDelegations(msgs, s.delegator)
	updates := find(msgs, "UPDATE_UNBONDING_DELEGATION")
	s.Require().Len(updates, 1)
	s.Require().Equal("6000000", updates[0]["amount"])
	s.Require().Equal(s.ctx.BlockHeight(), updates[0]["creation_height"])
	s.Require().NotNil(updates[0]["completion_time"])

	cancel.Amount = sdk.NewInt64Coin("uband", 6_000_000)
	_, msgs = s.hook.HandleTestMsg(s.ctx, cancel, s.execute(cancel))
	s.requireDelegations(msgs, s.delegator)
	updates = find(msgs, "UPDATE_UNBONDING_DELEGATION")
	s.Require().Len(updates, 1)
	s.Require().Equal("0", updates[0]["amount"])
}

func (s *EmitterTestSuite) TestLiquidStaking() {
	tokenize := &liquidtypes.MsgTokenizeShares{
		DelegatorAddress:    s.delegator.String(),
		ValidatorAddress:    s.validator.String(),
		Amount:              sdk.NewInt64Coin("uband", 40_000_000),
		TokenizedShareOwner: s.delegator.String(),
	}
	detail, msgs := s.hook.HandleTestMsg(s.ctx, tokenize, s.execute(tokenize))
	s.Require().Equal(tokenize.Amount, detail["amount"])
	record, err := s.app.LiquidKeeper.GetTokenizeShareRecord(s.ctx, 1)
	s.Require().NoError(err)
	s.requireDelegations(msgs, s.delegator, record.GetModuleAddress())

	// rewards are withdrawn from the delegation of the record
	validator, err := s.app.StakingKeeper.GetValidator(s.ctx, s.validator)
	s.Require().NoError(err)
	s.Require().NoError(s.app.DistrKeeper.AllocateTokensToValidator(
		s.ctx, validator, sdk.NewDecCoins(sdk.NewInt64DecCoin("uband", 1_000_000)),
	))
	s.ctx = s.ctx.WithBlockHeight(s.ctx.BlockHeight() + 1)
	s.Require().NoError(s.app.BankKeeper.SendCoinsFromAccountToModule(
		s.ctx, bandtesting.Alice.Address, "distribution", sdk.NewCoins(sdk.NewInt64Coin("uband", 1_000_000)),
	))
	withdraw := &liquidtypes.MsgWithdrawAllTokenizeShareRecordReward{OwnerAddress: s.delegator.String()}
	_, msgs = s.hook.HandleTestMsg(s.ctx, withdraw, s.execute(withdraw))
	updates := find(msgs, "UPDATE_DELEGATION")
	s.Require().Len(updates, 1)
	s.Require().Equal(record.GetModuleAddress(), updates[0]["delegator_address"])
	s.Require().NotEqual("0", updates[0]["last_ratio"])

	// redeem a part of the share tokens
	redeem := &liquidtypes.MsgRedeemTokensForShares{
		DelegatorAddress: s.delegator.String(),
		Amount:           sdk.NewInt64Coin(record.GetShareTokenDenom(), 10_000_000),
	}
	_, msgs = s.hook.HandleTestMsg(s.ctx, redeem, s.execute(redeem))
	s.requireDelegations(msgs, s.delegator, record.GetModuleAddress())
	s.Require().Empty(find(msgs, "REMOVE_DELEGATION"))

	// redeem the rest through authz, which removes the delegation of the record
	redeem.Amount = sdk.NewInt64Coin(record.GetShareTokenDenom(), 30_000_000)
	exec := authz.NewMsgExec(s.delegator, []sdk.Msg{redeem})
	_, msgs = s.hook.HandleTestMsg(s.ctx, &exec, s.execute(&exec))
	s.requireDelegations(msgs, s.delegator, record.GetModuleAddress())
	s.Require().NotEmpty(find(msgs, "REMOVE_DELEGATION"))
}

func (s *EmitterTestSuite) TestUpdateTunnelRoute() {
	creator := s.delegator.String()
	route := &tunneltypes.RouterRoute{DestinationChainID: "1", DestinationContractAddress: "0x1", DestinationGasLimit: 1}
	tunnel, err := tunneltypes.NewTunnel(1, 0, route, creator, nil, 60, sdk.NewCoins(), false, 1, creator)
	s.Require().NoError(err)
	s.app.TunnelKeeper.SetTunnel(s.ctx, tunnel)

	newRoute := &tunneltypes.RouterRoute{
		DestinationChainID: "1", DestinationContractAddress: "0x2", DestinationGasLimit: 2,
	}
	update, err := tunneltypes.NewMsgUpdateRoute(1, newRoute, creator)
	s.Require().NoError(err)
	detail, msgs := s.hook.HandleTestMsg(s.ctx, update, s.execute(update))
	s.Require().Equal(newRoute, detail["route"])
	tunnels := find(msgs, "SET_TUNNEL")
	s.Require().Len(tunnels, 1)
	s.Require().Equal(uint64(1), tunnels[0]["id"])
	s.Require().Equal(newRoute, tunnels[0]["route"])
}
