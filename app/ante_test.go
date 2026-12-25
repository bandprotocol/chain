package band

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
)

type mockAccountKeeper struct {
	ante.AccountKeeper
	unorderedEnabled bool
}

func (m mockAccountKeeper) UnorderedTransactionsEnabled() bool { return m.unorderedEnabled }

type mockTimeoutTx struct {
	sdk.Tx
	timeoutHeight    uint64
	timeoutTimestamp time.Time
	unordered        bool
}

func (t mockTimeoutTx) GetTimeoutHeight() uint64       { return t.timeoutHeight }
func (t mockTimeoutTx) GetTimeoutTimeStamp() time.Time { return t.timeoutTimestamp }
func (t mockTimeoutTx) GetUnordered() bool             { return t.unordered }

func TestTimeoutTimestampDecorator(t *testing.T) {
	ctx := sdk.NewContext(nil, cmtproto.Header{Height: 10}, true, nil)
	noopNext := func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) { return ctx, nil }
	ts := time.Unix(1_700_000_000, 1).UTC()

	tests := []struct {
		name             string
		unorderedEnabled bool
		tx               mockTimeoutTx
		expectErr        bool
	}{
		{name: "ordered without timeout_timestamp", tx: mockTimeoutTx{timeoutHeight: 15}},
		{name: "ordered with unix epoch zero", tx: mockTimeoutTx{timeoutTimestamp: time.Unix(0, 0).UTC()}},
		{name: "ordered with sub-second non-zero nanos", tx: mockTimeoutTx{timeoutTimestamp: time.Unix(0, 1).UTC()}, expectErr: true},
		{name: "ordered with far-future timestamp that overflows UnixNano to zero", tx: mockTimeoutTx{timeoutTimestamp: time.Unix(18446744073, 709551616).UTC()}, expectErr: true},
		{name: "ordered with timeout_timestamp (unordered disabled)", tx: mockTimeoutTx{timeoutTimestamp: ts}, expectErr: true},
		{name: "ordered with timeout_timestamp (unordered enabled)", unorderedEnabled: true, tx: mockTimeoutTx{timeoutTimestamp: ts}, expectErr: true},
		{name: "unordered with timeout_timestamp (unordered disabled)", tx: mockTimeoutTx{timeoutTimestamp: ts, unordered: true}, expectErr: true},
		{name: "unordered with timeout_timestamp (unordered enabled)", unorderedEnabled: true, tx: mockTimeoutTx{timeoutTimestamp: ts, unordered: true}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dec := NewTimeoutTimestampDecorator(mockAccountKeeper{unorderedEnabled: tc.unorderedEnabled})
			_, err := dec.AnteHandle(ctx, tc.tx, false, noopNext)
			if tc.expectErr {
				require.ErrorIs(t, err, sdkerrors.ErrNotSupported)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
