package band

import (
	"testing"

	"github.com/stretchr/testify/require"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
)

type testTimeoutTx struct {
	sdk.Tx
	timeoutHeight uint64
}

func (t testTimeoutTx) GetTimeoutHeight() uint64 { return t.timeoutHeight }

func TestCheckTxTimeoutHeightDecorator(t *testing.T) {
	dec := NewCheckTxTimeoutHeightDecorator(ante.NewTxTimeoutHeightDecorator())
	noopNext := func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		return ctx, nil
	}

	makeCtx := func(height int64, checkTx, reCheckTx bool) sdk.Context {
		ctx := sdk.NewContext(nil, cmtproto.Header{Height: height}, checkTx, nil)
		if reCheckTx {
			ctx = ctx.WithIsReCheckTx(true)
		}
		return ctx
	}

	tests := []struct {
		name          string
		blockHeight   int64
		timeoutHeight uint64
		checkTx       bool
		reCheckTx     bool
		simulate      bool
		expectErr     bool
	}{
		// CheckTx at height 100: earliest inclusion is 101
		{name: "CheckTx no timeout", blockHeight: 100, timeoutHeight: 0, checkTx: true, expectErr: false},
		{name: "CheckTx expired (< H)", blockHeight: 100, timeoutHeight: 99, checkTx: true, expectErr: true},
		{name: "CheckTx expired (== H)", blockHeight: 100, timeoutHeight: 100, checkTx: true, expectErr: true},
		{name: "CheckTx valid (H + 1)", blockHeight: 100, timeoutHeight: 101, checkTx: true, expectErr: false},

		// ReCheckTx at height 100: evicts timeout_height == 100 before PrepareProposal(101)
		{name: "ReCheckTx no timeout", blockHeight: 100, timeoutHeight: 0, checkTx: true, reCheckTx: true, expectErr: false},
		{name: "ReCheckTx expired (== H)", blockHeight: 100, timeoutHeight: 100, checkTx: true, reCheckTx: true, expectErr: true},
		{name: "ReCheckTx valid (H + 1)", blockHeight: 100, timeoutHeight: 101, checkTx: true, reCheckTx: true, expectErr: false},

		// FinalizeBlock at height 100: consensus unchanged (timeout_height == H still valid)
		{name: "FinalizeBlock no timeout", blockHeight: 100, timeoutHeight: 0, expectErr: false},
		{name: "FinalizeBlock expired (< H)", blockHeight: 100, timeoutHeight: 99, expectErr: true},
		{name: "FinalizeBlock valid (== H)", blockHeight: 100, timeoutHeight: 100, expectErr: false},
		{name: "FinalizeBlock valid (H + 1)", blockHeight: 100, timeoutHeight: 101, expectErr: false},

		// Simulate at height 100: delegates to standard decorator
		{name: "Simulate (== H)", blockHeight: 100, timeoutHeight: 100, checkTx: true, simulate: true, expectErr: false},

		// Height 0 edge case
		{name: "CheckTx height 0 no timeout", blockHeight: 0, timeoutHeight: 0, checkTx: true, expectErr: false},
		{name: "CheckTx height 0 timeout 1", blockHeight: 0, timeoutHeight: 1, checkTx: true, expectErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := makeCtx(tc.blockHeight, tc.checkTx, tc.reCheckTx)
			tx := testTimeoutTx{timeoutHeight: tc.timeoutHeight}
			_, err := dec.AnteHandle(ctx, tx, tc.simulate, noopNext)
			if tc.expectErr {
				require.ErrorIs(t, err, sdkerrors.ErrTxTimeoutHeight)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
