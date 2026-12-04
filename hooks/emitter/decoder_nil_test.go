package emitter

import (
	"testing"

	"github.com/stretchr/testify/require"

	abci "github.com/cometbft/cometbft/abci/types"

	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"github.com/bandprotocol/chain/v3/hooks/common"
	bandtsstypes "github.com/bandprotocol/chain/v3/x/bandtss/types"
	tunneltypes "github.com/bandprotocol/chain/v3/x/tunnel/types"
)

func TestDecodeMsgNilAnySafe(t *testing.T) {
	t.Run("MsgCreateValidator nil Pubkey", func(t *testing.T) {
		detail := make(common.JsDict)
		require.NotPanics(t, func() {
			DecodeMsgCreateValidator(&stakingtypes.MsgCreateValidator{
				ValidatorAddress: "bandvaloper1test",
				Pubkey:           nil,
			}, detail)
		})
		require.Equal(t, "", detail["pubkey"])
	})

	t.Run("MsgRequestSignature nil Content", func(t *testing.T) {
		detail := make(common.JsDict)
		require.NotPanics(t, func() {
			DecodeBandtssMsgRequestSignature(&bandtsstypes.MsgRequestSignature{
				Sender:  "band1test",
				Content: nil,
			}, detail)
		})
		require.NotContains(t, detail, "content_type")
	})

	t.Run("MsgCreateTunnel nil Route", func(t *testing.T) {
		detail := make(common.JsDict)
		require.NotPanics(t, func() {
			DecodeTunnelMsgCreateTunnel(&tunneltypes.MsgCreateTunnel{
				Creator: "band1test",
				Route:   nil,
			}, detail)
		})
		require.NotContains(t, detail, "route_type")
	})
}

func TestSplitTxEventsBoundsSafe(t *testing.T) {
	events := []abci.Event{
		{Type: "empty_attrs", Attributes: nil},
		{Type: "oob_high", Attributes: []abci.EventAttribute{{Key: "msg_index", Value: "5"}}},
		{Type: "oob_neg", Attributes: []abci.EventAttribute{{Key: "msg_index", Value: "-1"}}},
		{Type: "bad_idx", Attributes: []abci.EventAttribute{{Key: "msg_index", Value: "abc"}}},
		{Type: "valid", Attributes: []abci.EventAttribute{{Key: "msg_index", Value: "0"}}},
	}

	var txEvents []abci.Event
	var groups [][]abci.Event
	require.NotPanics(t, func() {
		txEvents, groups = splitTxEvents(1, events)
	})
	require.Len(t, txEvents, 4)
	require.Len(t, groups, 1)
	require.Len(t, groups[0], 1)
	require.Equal(t, "valid", groups[0][0].Type)
}
