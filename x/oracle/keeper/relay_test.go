package keeper_test

import (
	channeltypes "github.com/cosmos/ibc-go/v8/modules/core/04-channel/types"

	bandtesting "github.com/bandprotocol/chain/v3/testing"
	"github.com/bandprotocol/chain/v3/x/oracle/types"
)

func (suite *KeeperTestSuite) TestOnRecvPacketRejectsNonUnspecifiedTSSEncoder() {
	ctx := suite.ctx
	k := suite.oracleKeeper
	require := suite.Require()

	packet := channeltypes.NewPacket(
		nil, 1, "oracle", "channel-0", "oracle", "channel-0",
		channeltypes.Packet{}.TimeoutHeight, 0,
	)

	tssData := types.NewOracleRequestPacketData(
		"client-1", 1, []byte("calldata"), 1, 1, types.ENCODER_FULL_ABI,
		bandtesting.Coins100band, testDefaultPrepareGas, testDefaultExecuteGas,
	)
	_, err := k.OnRecvPacket(ctx, packet, tssData, alice)
	require.ErrorIs(err, types.ErrInvalidOracleEncoder)
}
