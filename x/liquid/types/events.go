// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package types

// liquid module event types
const (
	EventTypeTokenizeShares              = "tokenize_shares"
	EventTypeRedeemShares                = "redeem_shares"
	EventTypeTransferTokenizeShareRecord = "transfer_tokenize_share_record"
	EventTypeWithdrawTokenizeShareReward = "withdraw_tokenize_share_reward"

	AttributeKeyValidator       = "validator"
	AttributeKeyDelegator       = "delegator"
	AttributeKeyShareOwner      = "share_owner"
	AttributeKeyShareRecordID   = "share_record_id"
	AttributeKeyAmount          = "amount"
	AttributeKeyTokenizedShares = "tokenized_shares"
	AttributeKeyWithdrawAddress = "withdraw_address"
)
