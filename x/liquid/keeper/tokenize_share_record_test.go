// This file was copied from https://github.com/cosmos/gaia (x/liquid, commit eaf5e0987bf9)
// and modified by Band Protocol: import paths and lint fixes. Licensed under Apache-2.0, see x/liquid/LICENSE.

package keeper_test

import (
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"

	"github.com/bandprotocol/chain/v3/x/liquid/types"
)

func (s *KeeperTestSuite) TestGetLastTokenizeShareRecordId() {
	ctx, keeper := s.ctx, s.lsmKeeper
	lastTokenizeShareRecordID := keeper.GetLastTokenizeShareRecordID(ctx)
	s.Equal(lastTokenizeShareRecordID, uint64(0))
	keeper.SetLastTokenizeShareRecordID(ctx, 100)
	lastTokenizeShareRecordID = keeper.GetLastTokenizeShareRecordID(ctx)
	s.Equal(lastTokenizeShareRecordID, uint64(100))
}

func (s *KeeperTestSuite) TestGetTokenizeShareRecord() {
	ctx, keeper := s.ctx, s.lsmKeeper
	addrs := simtestutil.CreateIncrementalAccounts(2)

	owner1, owner2 := addrs[0], addrs[1]
	tokenizeShareRecord1 := types.TokenizeShareRecord{
		Id:            0,
		Owner:         owner1.String(),
		ModuleAccount: "test-module-account-1",
		Validator:     "test-validator",
	}
	tokenizeShareRecord2 := types.TokenizeShareRecord{
		Id:            1,
		Owner:         owner2.String(),
		ModuleAccount: "test-module-account-2",
		Validator:     "test-validator",
	}
	tokenizeShareRecord3 := types.TokenizeShareRecord{
		Id:            2,
		Owner:         owner1.String(),
		ModuleAccount: "test-module-account-3",
		Validator:     "test-validator",
	}
	err := keeper.AddTokenizeShareRecord(ctx, tokenizeShareRecord1)
	s.NoError(err)
	err = keeper.AddTokenizeShareRecord(ctx, tokenizeShareRecord2)
	s.NoError(err)
	err = keeper.AddTokenizeShareRecord(ctx, tokenizeShareRecord3)
	s.NoError(err)

	tokenizeShareRecord, err := keeper.GetTokenizeShareRecord(ctx, 2)
	s.NoError(err)
	s.Equal(tokenizeShareRecord, tokenizeShareRecord3)

	tokenizeShareRecord, err = keeper.GetTokenizeShareRecordByDenom(ctx, tokenizeShareRecord2.GetShareTokenDenom())
	s.NoError(err)
	s.Equal(tokenizeShareRecord, tokenizeShareRecord2)

	tokenizeShareRecords := keeper.GetAllTokenizeShareRecords(ctx)
	s.Equal(len(tokenizeShareRecords), 3)

	tokenizeShareRecords = keeper.GetTokenizeShareRecordsByOwner(ctx, owner1)
	s.Equal(len(tokenizeShareRecords), 2)

	tokenizeShareRecords = keeper.GetTokenizeShareRecordsByOwner(ctx, owner2)
	s.Equal(len(tokenizeShareRecords), 1)
}
