package cli

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/rpc/client/mock"

	"github.com/cosmos/cosmos-sdk/client"
)

func TestGetActivatingGroupIDsNilOrOfflineClient(t *testing.T) {
	groupIDs, err := getActivatingGroupIDs(context.Background(), client.Context{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "RPC client is not configured")
	require.Nil(t, groupIDs)

	// Even when Client is non-nil, Offline=true must refuse to make live RPC calls.
	offlineCtx := client.Context{Client: mock.Client{}, Offline: true}
	groupIDs, err = getActivatingGroupIDs(context.Background(), offlineCtx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "offline mode")
	require.Nil(t, groupIDs)
}
