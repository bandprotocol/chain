// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths changed. Licensed under Apache-2.0, see x/liquid/LICENSE.

package types

import (
	"fmt"
	"strconv"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/address"
)

func (r TokenizeShareRecord) GetModuleAddress() sdk.AccAddress {
	// NOTE: The module name is intentionally hard coded so that, if this
	// function were to move to a different module in future SDK version,
	// it would not break all the address lookups
	moduleName := "lsm"
	return address.Module(moduleName, []byte(r.ModuleAccount))
}

func (r TokenizeShareRecord) GetShareTokenDenom() string {
	return fmt.Sprintf("%s/%s", strings.ToLower(r.Validator), strconv.FormatUint(r.Id, 10))
}
