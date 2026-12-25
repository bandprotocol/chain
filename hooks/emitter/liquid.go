package emitter

import (
	"fmt"
	"strconv"
	"strings"

	abci "github.com/cometbft/cometbft/abci/types"

	"github.com/cosmos/gaia/v29/x/liquid/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"

	"github.com/bandprotocol/chain/v3/hooks/common"
)

// getTokenizeShareRecordAddress returns the address of the account that holds the delegation of the given record.
func getTokenizeShareRecordAddress(recordID string) (sdk.AccAddress, error) {
	id, err := strconv.ParseUint(recordID, 10, 64)
	if err != nil {
		return nil, err
	}
	record := types.TokenizeShareRecord{
		ModuleAccount: fmt.Sprintf("%s%d", types.TokenizeShareModuleAccountPrefix, id),
	}
	return record.GetModuleAddress(), nil
}

// emitLiquidDelegations updates the validator and the delegations of both the delegator and the record account.
func (h *Hook) emitLiquidDelegations(ctx sdk.Context, validator string, delegator string, recordID string) {
	valAddr, err := sdk.ValAddressFromBech32(validator)
	if err != nil {
		return
	}
	delAddr, err := sdk.AccAddressFromBech32(delegator)
	if err != nil {
		return
	}
	recordAddr, err := getTokenizeShareRecordAddress(recordID)
	if err != nil {
		return
	}

	h.emitUpdateValidatorAndDelegation(ctx, valAddr, delAddr)
	h.emitDelegation(ctx, valAddr, recordAddr)
}

// handleLiquidEventTokenizeShares implements emitter handler for the tokenize_shares event.
func (h *Hook) handleLiquidEventTokenizeShares(ctx sdk.Context, evMap common.EvMap) {
	h.emitLiquidDelegations(
		ctx,
		evMap[types.EventTypeTokenizeShares+"."+types.AttributeKeyValidator][0],
		evMap[types.EventTypeTokenizeShares+"."+types.AttributeKeyDelegator][0],
		evMap[types.EventTypeTokenizeShares+"."+types.AttributeKeyShareRecordID][0],
	)
}

// handleLiquidEventRedeemShares implements emitter handler for the redeem_shares event.
func (h *Hook) handleLiquidEventRedeemShares(ctx sdk.Context, evMap common.EvMap) {
	// the denom of a share token is {validator address}/{record id}
	amount := evMap[types.EventTypeRedeemShares+"."+types.AttributeKeyAmount][0]
	h.emitLiquidDelegations(
		ctx,
		evMap[types.EventTypeRedeemShares+"."+types.AttributeKeyValidator][0],
		evMap[types.EventTypeRedeemShares+"."+types.AttributeKeyDelegator][0],
		amount[strings.LastIndex(amount, "/")+1:],
	)
}

// handleLiquidMsgWithdrawReward updates every validator and delegation that the rewards are withdrawn from.
func (h *Hook) handleLiquidMsgWithdrawReward(ctx sdk.Context, events []abci.Event) {
	for _, event := range events {
		if event.Type != distrtypes.EventTypeWithdrawRewards {
			continue
		}
		evMap := parseEvents([]abci.Event{event})
		valAddr, err := sdk.ValAddressFromBech32(
			evMap[distrtypes.EventTypeWithdrawRewards+"."+distrtypes.AttributeKeyValidator][0],
		)
		if err != nil {
			continue
		}
		delAddr, err := sdk.AccAddressFromBech32(
			evMap[distrtypes.EventTypeWithdrawRewards+"."+distrtypes.AttributeKeyDelegator][0],
		)
		if err != nil {
			continue
		}
		h.emitUpdateValidatorReward(ctx, valAddr)
		h.emitDelegationAfterWithdrawReward(ctx, valAddr, delAddr)
	}
}
