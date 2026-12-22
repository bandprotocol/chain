// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var (
	_ sdk.Msg = (*MsgWithdrawTokenizeShareRecordReward)(nil)
	_ sdk.Msg = (*MsgWithdrawAllTokenizeShareRecordReward)(nil)
)

func NewMsgWithdrawTokenizeShareRecordReward(ownerAddr string, recordID uint64) *MsgWithdrawTokenizeShareRecordReward {
	return &MsgWithdrawTokenizeShareRecordReward{
		OwnerAddress: ownerAddr,
		RecordId:     recordID,
	}
}

func NewMsgWithdrawAllTokenizeShareRecordReward(ownerAddr string) *MsgWithdrawAllTokenizeShareRecordReward {
	return &MsgWithdrawAllTokenizeShareRecordReward{
		OwnerAddress: ownerAddr,
	}
}
