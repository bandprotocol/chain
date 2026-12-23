package yoda

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtbytes "github.com/cometbft/cometbft/libs/bytes"
	rpcclient "github.com/cometbft/cometbft/rpc/client"
	ctypes "github.com/cometbft/cometbft/rpc/core/types"

	"cosmossdk.io/log"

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
