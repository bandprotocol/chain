package yoda

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtbytes "github.com/cometbft/cometbft/libs/bytes"
	"github.com/cometbft/cometbft/mempool"
	rpcclient "github.com/cometbft/cometbft/rpc/client"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"

	"cosmossdk.io/log"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/crypto/keyring"
	"github.com/cosmos/cosmos-sdk/std"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/authz"

	"github.com/bandprotocol/chain/v3/app/params"
	"github.com/bandprotocol/chain/v3/pkg/filecache"
	"github.com/bandprotocol/chain/v3/x/oracle/types"
)

// mockQueryClient answers ABCI queries with the given responses in order.
type mockQueryClient struct {
	rpcclient.Client
	responses []abci.ResponseQuery
	calls     int
}

func (m *mockQueryClient) ABCIQuery(
	context.Context, string, cmtbytes.HexBytes,
) (*ctypes.ResultABCIQuery, error) {
	res := m.responses[m.calls]
	m.calls++
	return &ctypes.ResultABCIQuery{Response: res}, nil
}

// A node that answers with an error code must not make yoda use an empty executable.
func TestGetExecutableErrorCode(t *testing.T) {
	encodingConfig := params.MakeEncodingConfig()
	executable := []byte("#!/bin/sh\necho 1")
	failed := abci.ResponseQuery{Code: 1, Log: "file not found"}
	success := abci.ResponseQuery{
		Value: encodingConfig.Codec.MustMarshal(&types.QueryDataResponse{Data: executable}),
	}

	allowLevel, err := log.ParseLogLevel("error")
	require.NoError(t, err)
	l := NewLogger(allowLevel)

	// all tries fail
	client := &mockQueryClient{responses: []abci.ResponseQuery{failed, failed}}
	c := &Context{client: client, fileCache: filecache.New(t.TempDir()), maxTry: 2, encodingConfig: encodingConfig}
	_, err = GetExecutable(c, l, "hash")
	require.ErrorContains(t, err, "file not found")
	require.Equal(t, 2, client.calls)

	// a later try succeeds
	client = &mockQueryClient{responses: []abci.ResponseQuery{failed, success}}
	c.client = client
	got, err := GetExecutable(c, l, "hash")
	require.NoError(t, err)
	require.Equal(t, executable, got)
	require.Equal(t, 2, client.calls)
}

func TestGetExecutableShortContentNoPanic(t *testing.T) {
	dir := t.TempDir()
	fc := filecache.New(dir)

	shortData := []byte("#!/bin/sh\necho 1")
	require.Less(t, len(shortData), 32)
	hash := fc.AddFile(shortData)
	sum := sha256.Sum256(shortData)
	require.Equal(t, hex.EncodeToString(sum[:]), hash)

	c := &Context{
		fileCache: fc,
	}
	allowLevel, err := log.ParseLogLevel("debug")
	require.NoError(t, err)
	l := NewLogger(allowLevel)

	var got []byte
	require.NotPanics(t, func() {
		got, err = GetExecutable(c, l, hash)
	})
	require.NoError(t, err)
	require.Equal(t, shortData, got)
}

// mockTxClient loses the response of the first broadcast. That transaction then runs out of gas in a block.
type mockTxClient struct {
	rpcclient.Client
	account []byte
	txs     []cmttypes.Tx
}

func (m *mockTxClient) ABCIQueryWithOptions(
	context.Context, string, cmtbytes.HexBytes, rpcclient.ABCIQueryOptions,
) (*ctypes.ResultABCIQuery, error) {
	return &ctypes.ResultABCIQuery{Response: abci.ResponseQuery{Value: m.account}}, nil
}

func (m *mockTxClient) BroadcastTxSync(_ context.Context, tx cmttypes.Tx) (*ctypes.ResultBroadcastTx, error) {
	m.txs = append(m.txs, tx)
	switch len(m.txs) {
	case 1:
		return nil, context.DeadlineExceeded
	case 2:
		return nil, mempool.ErrTxInCache
	default:
		return &ctypes.ResultBroadcastTx{Hash: tx.Hash()}, nil
	}
}

func (m *mockTxClient) Tx(_ context.Context, hash []byte, _ bool) (*ctypes.ResultTx, error) {
	res := &ctypes.ResultTx{Hash: hash, Height: 1, Tx: m.txs[len(m.txs)-1]}
	if len(m.txs) == 2 {
		res.TxResult = abci.ExecTxResult{
			Codespace: sdkerrors.RootCodespace,
			Code:      sdkerrors.ErrOutOfGas.ABCICode(),
		}
	}
	return res, nil
}

func (m *mockTxClient) Block(context.Context, *int64) (*ctypes.ResultBlock, error) {
	return &ctypes.ResultBlock{Block: &cmttypes.Block{}}, nil
}

// A report whose broadcast response is lost must be waited for, and be sent again with more gas if needed.
func TestSubmitReportTxInMempoolCache(t *testing.T) {
	encodingConfig := params.MakeEncodingConfig()
	std.RegisterInterfaces(encodingConfig.InterfaceRegistry)
	authtypes.RegisterInterfaces(encodingConfig.InterfaceRegistry)
	authz.RegisterInterfaces(encodingConfig.InterfaceRegistry)
	types.RegisterInterfaces(encodingConfig.InterfaceRegistry)
	oldKb, oldCfg := kb, cfg
	t.Cleanup(func() { kb, cfg = oldKb, oldCfg })
	kb = keyring.NewInMemory(encodingConfig.Codec)
	cfg.ChainID = "test-chain"
	key, _, err := kb.NewMnemonic(
		"test", keyring.English, sdk.FullFundraiserPath, keyring.DefaultBIP39Passphrase, hd.Secp256k1,
	)
	require.NoError(t, err)
	address, err := key.GetAddress()
	require.NoError(t, err)

	account, err := codectypes.NewAnyWithValue(authtypes.NewBaseAccountWithAddress(address))
	require.NoError(t, err)
	client := &mockTxClient{
		account: encodingConfig.Codec.MustMarshal(&authtypes.QueryAccountResponse{Account: account}),
	}
	c := &Context{
		client:           client,
		encodingConfig:   encodingConfig,
		keys:             []*keyring.Record{key},
		freeKeys:         make(chan int64, 1),
		broadcastTimeout: time.Second,
		rpcPollInterval:  time.Millisecond,
		maxTry:           3,
		metricsEnabled:   true,
	}
	allowLevel, err := log.ParseLogLevel("info")
	require.NoError(t, err)

	msg := types.NewMsgReportData(1, []types.RawReport{types.NewRawReport(1, 0, []byte("1"))}, sdk.ValAddress(address))
	SubmitReport(c, NewLogger(allowLevel), 0, []ReportMsgWithKey{{msg: msg}})

	require.Len(t, client.txs, 3)
	require.Equal(t, client.txs[0], client.txs[1])
	require.NotEqual(t, client.txs[1], client.txs[2])
	require.Equal(t, int64(1), c.submittedCount)
	require.Len(t, c.freeKeys, 1)
}
