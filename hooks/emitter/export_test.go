package emitter

import (
	abci "github.com/cometbft/cometbft/abci/types"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/bandprotocol/chain/v3/hooks/common"
)

// HandleTestMsg handles a transaction message and returns the details and the messages to publish.
func (h *Hook) HandleTestMsg(ctx sdk.Context, msg sdk.Msg, events []abci.Event) (common.JsDict, []common.Message) {
	h.msgs = nil
	h.accsInTx = make(map[string]bool)
	detail := make(common.JsDict)
	DecodeMsg(msg, detail)
	h.handleMsg(ctx, []byte("hash"), msg, events, detail)
	return detail, h.msgs
}

// HandleTestEndBlockEvents handles the events of an end blocker and returns the messages to publish.
func (h *Hook) HandleTestEndBlockEvents(ctx sdk.Context, events []abci.Event) []common.Message {
	h.msgs = nil
	eventQuerier := NewEventQuerier(events)
	for i, event := range events {
		h.handleBeginBlockEndBlockEvent(ctx, event, i, eventQuerier, nil)
	}
	return h.msgs
}

// EncodeTestMessage encodes the value of the message to publish.
func EncodeTestMessage(msg common.Message) []byte {
	return encodeMessage(msg)
}
