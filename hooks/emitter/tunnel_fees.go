package emitter

import (
	"strings"

	abci "github.com/cometbft/cometbft/abci/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	tunneltypes "github.com/bandprotocol/chain/v3/x/tunnel/types"
)

// Fees stores the base fee and route fee for each sender.
type Fees struct {
	BaseFee  sdk.Coins
	RouteFee sdk.Coins
}

// getTunnelSenderFeesMap returns the fees for each sender in event transfers.
func getTunnelSenderFeesMap(ctx sdk.Context, hook Hook, events []abci.Event) map[string]Fees {
	senderFeesMap := make(map[string]Fees)
	for _, event := range events {
		if event.Type == banktypes.EventTypeTransfer {
			evMap := parseEvents([]abci.Event{event})

			sender := evMap[banktypes.EventTypeTransfer+"."+banktypes.AttributeKeySender][0]
			recipient := evMap[banktypes.EventTypeTransfer+"."+banktypes.AttributeKeyRecipient][0]

			amount, err := sdk.ParseCoinsNormalized(
				evMap[banktypes.EventTypeTransfer+"."+sdk.AttributeKeyAmount][0],
			)
			if err != nil {
				continue
			}

			// Filter out all tunnel minted coins
			filteredAmount := sdk.NewCoins()
			for _, coin := range amount {
				if !strings.HasPrefix(coin.Denom, tunneltypes.HookDenomPrefix) {
					filteredAmount = filteredAmount.Add(coin)
				}
			}
			if filteredAmount.IsZero() {
				continue
			}

			// NOTE: do not use GetModuleAccount here, as it writes to the state if the account does not exist.
			tunnelModuleAddr := hook.accountKeeper.GetModuleAddress(tunneltypes.ModuleName)

			fees := senderFeesMap[sender]

			if recipient == tunnelModuleAddr.String() {
				fees.BaseFee = fees.BaseFee.Add(filteredAmount...)
			} else {
				fees.RouteFee = fees.RouteFee.Add(filteredAmount...)
			}

			senderFeesMap[sender] = fees
		}
	}

	return senderFeesMap
}
