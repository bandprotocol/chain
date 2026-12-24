package keeper

import (
	channeltypes "github.com/cosmos/ibc-go/v8/modules/core/04-channel/types"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/bandprotocol/chain/v3/x/oracle/types"
)

// OnRecvPacket processes a cross chain oracle request. Data source fees
// are collected from the relayer account.
func (k Keeper) OnRecvPacket(
	ctx sdk.Context,
	packet channeltypes.Packet,
	data types.OracleRequestPacketData,
	relayer sdk.AccAddress,
) (types.RequestID, error) {
	if err := data.ValidateBasic(); err != nil {
		return 0, err
	}
	if data.TSSEncoder != types.ENCODER_UNSPECIFIED {
		return 0, types.ErrInvalidOracleEncoder.Wrap("TSS signing is not supported for IBC oracle requests")
	}
	ibcChannel := types.NewIBCChannel(packet.DestinationPort, packet.DestinationChannel)

	return k.PrepareRequest(ctx, &data, relayer, &ibcChannel)
}
