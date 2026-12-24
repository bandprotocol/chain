package band

import (
	"context"

	"google.golang.org/grpc"

	"github.com/cometbft/cometbft/crypto"

	addresscodec "cosmossdk.io/core/address"
	"cosmossdk.io/core/appmodule"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/module"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	"github.com/cosmos/cosmos-sdk/x/auth/vesting"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
)

var (
	_ module.AppModuleBasic = vestingAppModule{}
	_ module.AppModule      = vestingAppModule{}
	_ appmodule.AppModule   = vestingAppModule{}
	_ appmodule.HasServices = vestingAppModule{}
)

// vestingAppModule wraps the Cosmos SDK vesting module to enforce standard
// 20-byte recipient account addresses when creating vesting accounts.
type vestingAppModule struct {
	vesting.AppModule

	accountKeeper authkeeper.AccountKeeper
	bankKeeper    vestingtypes.BankKeeper
}

func newVestingAppModule(ak authkeeper.AccountKeeper, bk vestingtypes.BankKeeper) vestingAppModule {
	return vestingAppModule{
		AppModule:     vesting.NewAppModule(ak, bk),
		accountKeeper: ak,
		bankKeeper:    bk,
	}
}

// RegisterServices registers module services with 20-byte recipient validation.
func (am vestingAppModule) RegisterServices(registrar grpc.ServiceRegistrar) error {
	vestingtypes.RegisterMsgServer(registrar, vestingMsgServer{
		MsgServer:    vesting.NewMsgServerImpl(am.accountKeeper, am.bankKeeper),
		addressCodec: am.accountKeeper.AddressCodec(),
	})
	return nil
}

type vestingMsgServer struct {
	vestingtypes.MsgServer
	addressCodec addresscodec.Codec
}

func (s vestingMsgServer) validateRecipientAddress(toAddr string) error {
	bz, err := s.addressCodec.StringToBytes(toAddr)
	if err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid 'to' address: %s", toAddr)
	}
	if len(bz) != crypto.AddressSize {
		return sdkerrors.ErrInvalidAddress.Wrapf(
			"invalid 'to' address length: expected %d bytes, got %d",
			crypto.AddressSize,
			len(bz),
		)
	}
	return nil
}

func (s vestingMsgServer) CreateVestingAccount(
	ctx context.Context,
	msg *vestingtypes.MsgCreateVestingAccount,
) (*vestingtypes.MsgCreateVestingAccountResponse, error) {
	if err := s.validateRecipientAddress(msg.ToAddress); err != nil {
		return nil, err
	}
	return s.MsgServer.CreateVestingAccount(ctx, msg)
}

func (s vestingMsgServer) CreatePermanentLockedAccount(
	ctx context.Context,
	msg *vestingtypes.MsgCreatePermanentLockedAccount,
) (*vestingtypes.MsgCreatePermanentLockedAccountResponse, error) {
	if err := s.validateRecipientAddress(msg.ToAddress); err != nil {
		return nil, err
	}
	return s.MsgServer.CreatePermanentLockedAccount(ctx, msg)
}

func (s vestingMsgServer) CreatePeriodicVestingAccount(
	ctx context.Context,
	msg *vestingtypes.MsgCreatePeriodicVestingAccount,
) (*vestingtypes.MsgCreatePeriodicVestingAccountResponse, error) {
	if err := s.validateRecipientAddress(msg.ToAddress); err != nil {
		return nil, err
	}
	return s.MsgServer.CreatePeriodicVestingAccount(ctx, msg)
}
