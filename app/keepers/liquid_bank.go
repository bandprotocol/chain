package keepers

import (
	"context"

	liquidtypes "github.com/cosmos/gaia/v29/x/liquid/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
)

var _ liquidtypes.BankKeeper = liquidBankKeeper{}

// liquidBankKeeper hides locked coins from x/liquid. x/liquid sends the whole balance of a record account to the
// reward owner, which would fail if a vesting account already exists at the address of the record.
type liquidBankKeeper struct {
	bankkeeper.Keeper
}

// GetAllBalances returns only the spendable balances of the account.
func (k liquidBankKeeper) GetAllBalances(ctx context.Context, addr sdk.AccAddress) sdk.Coins {
	return k.SpendableCoins(ctx, addr)
}
