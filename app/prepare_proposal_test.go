package band_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/cosmos/cosmos-sdk/client"
	clienttx "github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txsigning "github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	band "github.com/bandprotocol/chain/v3/app"
	bandtesting "github.com/bandprotocol/chain/v3/testing"
	oracletypes "github.com/bandprotocol/chain/v3/x/oracle/types"
)

func signTestTx(
	t *testing.T,
	txConfig client.TxConfig,
	chainID string,
	acc bandtesting.Account,
	accNum, seq, gas uint64,
	fee sdk.Coins,
	timeoutTimestamp time.Time,
	msgs ...sdk.Msg,
) []byte {
	t.Helper()

	txBuilder := txConfig.NewTxBuilder()
	require.NoError(t, txBuilder.SetMsgs(msgs...))
	txBuilder.SetGasLimit(gas)
	txBuilder.SetFeeAmount(fee)
	if !timeoutTimestamp.IsZero() {
		txBuilder.SetTimeoutTimestamp(timeoutTimestamp)
	}

	signMode, err := authsigning.APISignModeToInternal(txConfig.SignModeHandler().DefaultMode())
	require.NoError(t, err)

	sigV2 := txsigning.SignatureV2{
		PubKey: acc.PubKey,
		Data: &txsigning.SingleSignatureData{
			SignMode:  signMode,
			Signature: nil,
		},
		Sequence: seq,
	}
	require.NoError(t, txBuilder.SetSignatures(sigV2))

	signerData := authsigning.SignerData{
		Address:       acc.Address.String(),
		ChainID:       chainID,
		AccountNumber: accNum,
		Sequence:      seq,
		PubKey:        acc.PubKey,
	}
	sigV2, err = clienttx.SignWithPrivKey(
		context.Background(),
		signMode,
		signerData,
		txBuilder,
		acc.PrivKey,
		txConfig,
		seq,
	)
	require.NoError(t, err)
	require.NoError(t, txBuilder.SetSignatures(sigV2))

	txBytes, err := txConfig.TxEncoder()(txBuilder.GetTx())
	require.NoError(t, err)
	return txBytes
}

func getAccNumSeq(t *testing.T, app *band.BandApp, height int64, blockTime time.Time, addr sdk.AccAddress) (uint64, uint64) {
	t.Helper()
	ctx := app.NewUncachedContext(false, cmtproto.Header{Height: height, Time: blockTime})
	acc := app.AccountKeeper.GetAccount(ctx, addr)
	require.NotNil(t, acc)
	return acc.GetAccountNumber(), acc.GetSequence()
}

func TestPrepareProposalVerifiesTimeoutTimestamp(t *testing.T) {
	dir := testutil.GetTempDir(t)
	app := bandtesting.SetupWithCustomHome(false, dir)
	txConfig := app.GetTxConfig()
	chainID := app.ChainID()

	t1 := time.Unix(1_700_000_000, 0).UTC()
	_, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: app.LastBlockHeight() + 1,
		Time:   t1,
	})
	require.NoError(t, err)
	_, err = app.Commit()
	require.NoError(t, err)

	sendCoins := sdk.NewCoins(sdk.NewInt64Coin("uband", 1000))
	highFee := sdk.NewCoins(sdk.NewInt64Coin("uband", 50_000))
	normalFee := sdk.NewCoins(sdk.NewInt64Coin("uband", 5_000))

	// 1. A transaction with a non-expired TimeoutTimestamp (--timeout-duration) is
	// included by PrepareProposal and executed normally in FinalizeBlock.
	aliceNum, aliceSeq := getAccNumSeq(t, app, app.LastBlockHeight(), t1, bandtesting.Alice.Address)
	validTimeoutTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Alice,
		aliceNum,
		aliceSeq,
		200_000,
		normalFee,
		t1.Add(30*time.Second),
		banktypes.NewMsgSend(bandtesting.Alice.Address, bandtesting.Bob.Address, sendCoins),
	)

	checkRes, err := app.CheckTx(&abci.RequestCheckTx{Tx: validTimeoutTx, Type: abci.CheckTxType_New})
	require.NoError(t, err)
	require.Equal(t, uint32(0), checkRes.Code)

	t2 := t1.Add(2 * time.Second)
	nextHeight := app.LastBlockHeight() + 1
	prepRes, err := app.PrepareProposal(&abci.RequestPrepareProposal{
		MaxTxBytes:      1_000_000,
		Height:          nextHeight,
		Time:            t2,
		ProposerAddress: bandtesting.Validators[0].Address.Bytes(),
	})
	require.NoError(t, err)
	require.Equal(t, [][]byte{validTimeoutTx}, prepRes.Txs)

	finRes, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: nextHeight,
		Time:   t2,
		Txs:    prepRes.Txs,
	})
	require.NoError(t, err)
	require.Len(t, finRes.TxResults, 1)
	require.Equal(t, uint32(0), finRes.TxResults[0].Code)
	_, err = app.Commit()
	require.NoError(t, err)

	// 2. A transaction whose TimeoutTimestamp expires before the next block's
	// PrepareProposal time — along with any chained seq+1 transaction behind it —
	// is skipped and evicted from the mempool without displacing valid transactions.
	aliceNum, aliceSeq = getAccNumSeq(t, app, app.LastBlockHeight(), t2, bandtesting.Alice.Address)
	bobNum, bobSeq := getAccNumSeq(t, app, app.LastBlockHeight(), t2, bandtesting.Bob.Address)

	expiredTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Alice,
		aliceNum,
		aliceSeq,
		5_000_000,
		highFee,
		t2.Add(time.Nanosecond),
		banktypes.NewMsgSend(bandtesting.Alice.Address, bandtesting.Bob.Address, sendCoins),
	)
	chainedSeqPlusOneTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Alice,
		aliceNum,
		aliceSeq+1,
		5_000_000,
		highFee,
		time.Time{},
		banktypes.NewMsgSend(bandtesting.Alice.Address, bandtesting.Bob.Address, sendCoins),
	)
	bobValidTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Bob,
		bobNum,
		bobSeq,
		200_000,
		normalFee,
		time.Time{},
		banktypes.NewMsgSend(bandtesting.Bob.Address, bandtesting.Alice.Address, sendCoins),
	)

	for _, bz := range [][]byte{expiredTx, chainedSeqPlusOneTx, bobValidTx} {
		res, err := app.CheckTx(&abci.RequestCheckTx{Tx: bz, Type: abci.CheckTxType_New})
		require.NoError(t, err)
		require.Equal(t, uint32(0), res.Code)
	}
	require.Equal(t, 3, app.Mempool().CountTx())

	t3 := t2.Add(2 * time.Second)
	nextHeight = app.LastBlockHeight() + 1
	prepRes, err = app.PrepareProposal(&abci.RequestPrepareProposal{
		MaxTxBytes:      1_000_000,
		Height:          nextHeight,
		Time:            t3,
		ProposerAddress: bandtesting.Validators[0].Address.Bytes(),
	})
	require.NoError(t, err)
	require.Equal(t, [][]byte{bobValidTx}, prepRes.Txs)
	// Expired tx and dependent seq+1 tx were evicted; only bobValidTx remains until FinalizeBlock.
	require.Equal(t, 1, app.Mempool().CountTx())

	finRes, err = app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: nextHeight,
		Time:   t3,
		Txs:    prepRes.Txs,
	})
	require.NoError(t, err)
	require.Len(t, finRes.TxResults, 1)
	require.Equal(t, uint32(0), finRes.TxResults[0].Code)
	_, err = app.Commit()
	require.NoError(t, err)
	require.Equal(t, 0, app.Mempool().CountTx())

	// 3. Cross-lane case: an expired seq tx in defaultLane also evicts a dependent
	// seq+1 tx in an earlier lane (oracleRequestLane).
	aliceNum, aliceSeq = getAccNumSeq(t, app, app.LastBlockHeight(), t3, bandtesting.Alice.Address)
	expiredDefaultLaneTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Alice,
		aliceNum,
		aliceSeq,
		5_000_000,
		highFee,
		t3.Add(time.Nanosecond),
		banktypes.NewMsgSend(bandtesting.Alice.Address, bandtesting.Bob.Address, sendCoins),
	)
	crossLaneSeqPlusOneTx := signTestTx(
		t,
		txConfig,
		chainID,
		bandtesting.Alice,
		aliceNum,
		aliceSeq+1,
		5_000_000,
		highFee,
		time.Time{},
		oracletypes.NewMsgRequestData(
			1,
			[]byte("calldata"),
			1,
			1,
			"test",
			sendCoins,
			bandtesting.TestDefaultPrepareGas,
			bandtesting.TestDefaultExecuteGas,
			bandtesting.Alice.Address,
			0,
		),
	)

	for _, bz := range [][]byte{expiredDefaultLaneTx, crossLaneSeqPlusOneTx} {
		res, err := app.CheckTx(&abci.RequestCheckTx{Tx: bz, Type: abci.CheckTxType_New})
		require.NoError(t, err)
		require.Equal(t, uint32(0), res.Code)
	}
	require.Equal(t, 2, app.Mempool().CountTx())

	t4 := t3.Add(2 * time.Second)
	nextHeight = app.LastBlockHeight() + 1
	prepRes, err = app.PrepareProposal(&abci.RequestPrepareProposal{
		MaxTxBytes:      1_000_000,
		Height:          nextHeight,
		Time:            t4,
		ProposerAddress: bandtesting.Validators[0].Address.Bytes(),
	})
	require.NoError(t, err)
	require.Empty(t, prepRes.Txs)
	require.Equal(t, 0, app.Mempool().CountTx())
}
