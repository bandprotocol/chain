package band_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"

	clienttx "github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	bandtesting "github.com/bandprotocol/chain/v3/testing"
)

// TestAnteHandlerTimeoutTimestamp checks that TimeoutTimestampDecorator is part of the ante handler of the app.
func TestAnteHandlerTimeoutTimestamp(t *testing.T) {
	app := bandtesting.SetupWithCustomHome(false, testutil.GetTempDir(t))
	now := time.Unix(1_700_000_000, 0).UTC()
	_, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{Height: app.LastBlockHeight() + 1, Time: now})
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)

	sender := bandtesting.Alice
	txConfig := app.GetTxConfig()
	account := app.AccountKeeper.GetAccount(app.NewContext(true), sender.Address)

	checkTx := func(timeoutTimestamp time.Time) *abci.ResponseCheckTx {
		builder := txConfig.NewTxBuilder()
		require.NoError(t, builder.SetMsgs(banktypes.NewMsgSend(
			sender.Address,
			bandtesting.Bob.Address,
			sdk.NewCoins(sdk.NewInt64Coin("uband", 1)),
		)))
		builder.SetGasLimit(300_000)
		builder.SetFeeAmount(sdk.NewCoins(sdk.NewInt64Coin("uband", 100_000)))
		builder.SetTimeoutTimestamp(timeoutTimestamp)

		// the signer info must be set before signing
		signMode := signing.SignMode_SIGN_MODE_DIRECT
		require.NoError(t, builder.SetSignatures(signing.SignatureV2{
			PubKey:   sender.PubKey,
			Data:     &signing.SingleSignatureData{SignMode: signMode},
			Sequence: account.GetSequence(),
		}))
		signature, err := clienttx.SignWithPrivKey(
			context.Background(),
			signMode,
			authsigning.SignerData{
				Address:       sender.Address.String(),
				ChainID:       app.ChainID(),
				AccountNumber: account.GetAccountNumber(),
				Sequence:      account.GetSequence(),
				PubKey:        sender.PubKey,
			},
			builder,
			sender.PrivKey,
			txConfig,
			account.GetSequence(),
		)
		require.NoError(t, err)
		require.NoError(t, builder.SetSignatures(signature))

		txBytes, err := txConfig.TxEncoder()(builder.GetTx())
		require.NoError(t, err)
		res, err := app.CheckTx(&abci.RequestCheckTx{Tx: txBytes, Type: abci.CheckTxType_New})
		require.NoError(t, err)
		return res
	}

	res := checkTx(now.Add(time.Minute))
	require.Equal(t, sdkerrors.ErrNotSupported.Codespace(), res.Codespace)
	require.Equal(t, sdkerrors.ErrNotSupported.ABCICode(), res.Code, res.Log)

	// the same transaction without timeout_timestamp is accepted
	res = checkTx(time.Time{})
	require.Equal(t, abci.CodeTypeOK, res.Code, res.Log)
}
