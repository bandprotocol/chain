package band_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/crypto"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/address"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	"github.com/cosmos/cosmos-sdk/x/authz"

	bandtesting "github.com/bandprotocol/chain/v3/testing"
)

func TestVestingAccountRecipientAddressLength(t *testing.T) {
	dir := testutil.GetTempDir(t)
	app := bandtesting.SetupWithCustomHome(false, dir)
	now := time.Unix(1_700_000_000, 0)
	_, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: app.LastBlockHeight() + 1, Time: now})
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)

	ctx := app.NewUncachedContext(false, cmtproto.Header{
		Height: app.LastBlockHeight() + 1,
		Time:   now,
	})

	funder := bandtesting.Alice.Address
	amount := sdk.NewCoins(sdk.NewInt64Coin("uband", 1000))

	addr20A := sdk.AccAddress(bytes.Repeat([]byte{0x11}, crypto.AddressSize))
	addr20B := sdk.AccAddress(bytes.Repeat([]byte{0x12}, crypto.AddressSize))
	addr20C := sdk.AccAddress(bytes.Repeat([]byte{0x13}, crypto.AddressSize))
	require.Len(t, addr20A, 20)

	addr32A := sdk.AccAddress(address.Module("test", []byte("subaccount_a")))
	addr32B := sdk.AccAddress(address.Module("test", []byte("subaccount_b")))
	addr32C := sdk.AccAddress(address.Module("test", []byte("subaccount_c")))
	require.Len(t, addr32A, 32)

	execMsg := func(msg sdk.Msg) error {
		handler := app.MsgServiceRouter().Handler(msg)
		require.NotNil(t, handler)
		_, err := handler(ctx, msg)
		return err
	}

	// Standard 20-byte recipient addresses succeed for all vesting creation messages.
	require.NoError(t, execMsg(vestingtypes.NewMsgCreateVestingAccount(
		funder,
		addr20A,
		amount,
		now.Add(time.Hour).Unix(),
		false,
	)))
	require.NotNil(t, app.AccountKeeper.GetAccount(ctx, addr20A))

	require.NoError(t, execMsg(vestingtypes.NewMsgCreatePermanentLockedAccount(
		funder,
		addr20B,
		amount,
	)))
	require.NotNil(t, app.AccountKeeper.GetAccount(ctx, addr20B))

	require.NoError(t, execMsg(vestingtypes.NewMsgCreatePeriodicVestingAccount(
		funder,
		addr20C,
		now.Unix(),
		vestingtypes.Periods{{Length: 3600, Amount: amount}},
	)))
	require.NotNil(t, app.AccountKeeper.GetAccount(ctx, addr20C))

	// Non-20-byte (32-byte) recipient addresses are rejected across all vesting creation messages.
	err = execMsg(vestingtypes.NewMsgCreateVestingAccount(
		funder,
		addr32A,
		amount,
		now.Add(time.Hour).Unix(),
		false,
	))
	require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	require.Nil(t, app.AccountKeeper.GetAccount(ctx, addr32A))

	err = execMsg(vestingtypes.NewMsgCreatePermanentLockedAccount(
		funder,
		addr32B,
		amount,
	))
	require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	require.Nil(t, app.AccountKeeper.GetAccount(ctx, addr32B))

	err = execMsg(vestingtypes.NewMsgCreatePeriodicVestingAccount(
		funder,
		addr32C,
		now.Unix(),
		vestingtypes.Periods{{Length: 3600, Amount: amount}},
	))
	require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	require.Nil(t, app.AccountKeeper.GetAccount(ctx, addr32C))

	// Dispatch via authz.MsgExec is also rejected because MsgExec routes through MsgServiceRouter.
	msgExec := authz.NewMsgExec(funder, []sdk.Msg{
		vestingtypes.NewMsgCreatePermanentLockedAccount(funder, addr32B, amount),
	})
	err = execMsg(&msgExec)
	require.ErrorIs(t, err, sdkerrors.ErrInvalidAddress)
	require.Nil(t, app.AccountKeeper.GetAccount(ctx, addr32B))
}
