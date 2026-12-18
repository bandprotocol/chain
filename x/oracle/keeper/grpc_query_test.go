package keeper_test

import (
	"context"
	"encoding/hex"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/cosmos/cosmos-sdk/baseapp"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	"github.com/cosmos/cosmos-sdk/x/authz"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	bandtesting "github.com/bandprotocol/chain/v3/testing"
	"github.com/bandprotocol/chain/v3/x/oracle/keeper"
	"github.com/bandprotocol/chain/v3/x/oracle/types"
)

func (suite *KeeperTestSuite) setupBondedActiveValidator(v ValidatorWithValAddress) {
	bondedVal := v.Validator
	bondedVal.Status = stakingtypes.Bonded
	suite.stakingKeeper.EXPECT().
		Validator(gomock.Any(), v.Address).
		Return(bondedVal, nil).
		AnyTimes()
	err := suite.oracleKeeper.Activate(suite.ctx, v.Address)
	suite.Require().NoError(err)
}

// -----------------------------------------
// --- Test for QueryRequestVerification ---
// -----------------------------------------

func (suite *KeeperTestSuite) TestRequestVerificationValid() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper
	k.SetRequest(ctx, types.RequestID(1), defaultRequest())
	k.SetRequestCount(ctx, 1)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      suite.ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	expectedResult := &types.QueryRequestVerificationResponse{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		IsDelay:      false,
	}
	require.NoError(err, "RequestVerification should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedRequestIDNotExist() {
	suite.setupBondedActiveValidator(validators[0])
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      suite.ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    2,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "unable to get request from chain", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationInDelayRange() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      suite.ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    5,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
		MaxDelay:     5,
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	expectedResult := &types.QueryRequestVerificationResponse{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    5,
		ExternalId:   1,
		DataSourceId: 1,
		IsDelay:      true,
	}
	require.NoError(err, "RequestVerification should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedExceedDelayRange() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    6,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
		MaxDelay:     5,
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "unable to get request from chain", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedDataSourceIDNotMatch() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper
	k.SetRequest(ctx, types.RequestID(1), defaultRequest())
	k.SetRequestCount(ctx, 1)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 2,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(
		err.Error(),
		"is not match with data source id provided in request",
		"RequestVerification should failed",
	)
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedChainIDNotMatch() {
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      "other-chain-id",
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(
		err.Error(),
		"provided chain ID does not match the validator's chain ID",
		"RequestVerification should failed",
	)
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedInvalidValidatorAddr() {
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    "someRandomString",
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "unable to parse validator address", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedInvalidReporterPubKey() {
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     "RANDOM STRING",
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "unable to get reporter's public key", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedEmptySignature() {
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:    ctx.ChainID(),
		Validator:  validators[0].Address.String(),
		RequestId:  1,
		ExternalId: 1,
		Reporter:   hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "invalid reporter's signature", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedReporterUnauthorized() {
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[1].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[1].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "is not an authorized reporter of", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedUnselectedValidator() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper

	request := defaultRequest()
	request.RequestedValidators = []string{validators[1].Address.String()}

	k.SetRequest(ctx, types.RequestID(1), request)
	k.SetRequestCount(ctx, 1)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "is not assigned for request ID", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedNoDataSourceFound() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper

	request := defaultRequest()
	request.RawRequests = []types.RawRequest{}
	k.SetRequest(ctx, types.RequestID(1), request)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "no data source required by the request", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedValidatorAlreadyReported() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper
	k.SetRequest(ctx, types.RequestID(1), defaultRequest())
	k.SetRequestCount(ctx, 1)

	err := k.AddReport(
		ctx,
		types.RequestID(1),
		validators[0].Address, true, []types.RawReport{
			types.NewRawReport(1, 0, []byte("testdata")),
			types.NewRawReport(2, 0, []byte("testdata")),
			types.NewRawReport(3, 0, []byte("testdata")),
		},
	)
	require.NoError(err)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(context.Background(), req)

	require.Contains(err.Error(), "already submitted data report", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

func (suite *KeeperTestSuite) TestRequestVerificationFailedRequestAlreadyExpired() {
	suite.setupBondedActiveValidator(validators[0])
	ctx := suite.ctx
	require := suite.Require()
	k := suite.oracleKeeper
	k.SetRequest(ctx, types.RequestID(1), defaultRequest())
	k.SetRequestCount(ctx, 1)

	ctx = ctx.WithBlockHeight(1000)
	encCfg := moduletestutil.MakeTestEncodingConfig()
	queryHelper := baseapp.NewQueryServerTestHelper(ctx, encCfg.InterfaceRegistry)
	types.RegisterQueryServer(queryHelper, keeper.Querier{
		Keeper: suite.oracleKeeper,
	})
	querier := types.NewQueryClient(queryHelper)

	req := &types.QueryRequestVerificationRequest{
		ChainId:      ctx.ChainID(),
		Validator:    validators[0].Address.String(),
		RequestId:    1,
		ExternalId:   1,
		DataSourceId: 1,
		Reporter:     hex.EncodeToString(reporterPrivKey.PubKey().Bytes()),
	}

	requestVerification := types.NewRequestVerification(
		req.ChainId,
		validators[0].Address,
		types.RequestID(req.RequestId),
		types.ExternalID(req.ExternalId),
		types.DataSourceID(req.DataSourceId),
	)
	signature, err := reporterPrivKey.Sign(requestVerification.GetSignBytes())
	require.NoError(err)
	req.Signature = signature

	res, err := querier.RequestVerification(ctx, req)

	require.Contains(err.Error(), "Request with ID 1 is already expired", "RequestVerification should failed")
	require.Nil(res, "response should be nil")
}

// ------------------------------
// --- Test for QueryReporters --
// ------------------------------

func (suite *KeeperTestSuite) TestGetReporters() {
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryReportersRequest{
		ValidatorAddress: validators[0].Address.String(),
	}
	res, err := querier.Reporters(context.Background(), req)

	expectedResult := &types.QueryReportersResponse{
		Reporter: []string{reporterAddr.String()},
	}
	require.NoError(err, "Reporters should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

func (suite *KeeperTestSuite) TestGetExpiredReporters() {
	ctx := suite.ctx
	require := suite.Require()

	ctx = ctx.WithBlockTime(ctx.BlockTime().Add(10 * time.Minute))
	encCfg := moduletestutil.MakeTestEncodingConfig()
	queryHelper := baseapp.NewQueryServerTestHelper(ctx, encCfg.InterfaceRegistry)
	types.RegisterQueryServer(queryHelper, keeper.Querier{
		Keeper: suite.oracleKeeper,
	})
	querier := types.NewQueryClient(queryHelper)

	req := &types.QueryReportersRequest{
		ValidatorAddress: validators[0].Address.String(),
	}
	res, err := querier.Reporters(ctx, req)

	expectedResult := &types.QueryReportersResponse{
		Reporter: []string(nil),
	}
	require.NoError(err, "Reporters should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

// -------------------------------
// --- Test for QueryIsReporter --
// -------------------------------

func (suite *KeeperTestSuite) TestIsReporter() {
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryIsReporterRequest{
		ValidatorAddress: validators[0].Address.String(),
		ReporterAddress:  reporterAddr.String(),
	}
	res, err := querier.IsReporter(context.Background(), req)

	expectedResult := &types.QueryIsReporterResponse{
		IsReporter: true,
	}
	require.NoError(err, "IsReporter should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

func (suite *KeeperTestSuite) TestIsNotReporter() {
	querier := suite.queryClient
	require := suite.Require()

	req := &types.QueryIsReporterRequest{
		ValidatorAddress: validators[1].Address.String(),
		ReporterAddress:  reporterAddr.String(),
	}
	res, err := querier.IsReporter(context.Background(), req)

	expectedResult := &types.QueryIsReporterResponse{
		IsReporter: false,
	}
	require.NoError(err, "IsReporter should success")
	require.Equal(expectedResult, res, "Expected result should be matched")
}

// ------------------------------------
// --- Test for QueryPendingRequests --
// ------------------------------------

func (suite *KeeperTestSuite) TestPendingRequestsSuccess() {
	ctx := suite.ctx
	querier := suite.queryClient
	require := suite.Require()
	k := suite.oracleKeeper

	assignedButPendingReq := types.NewRequest(
		1,
		basicCalldata,
		[]sdk.ValAddress{validators[0].Address},
		1,
		1,
		bandtesting.ParseTime(0),
		"",
		[]types.RawRequest{
			types.NewRawRequest(1, 1, []byte("testdata")),
			types.NewRawRequest(2, 2, []byte("testdata")),
			types.NewRawRequest(3, 3, []byte("testdata")),
		},
		nil,
		0,
		0,
		bandtesting.FeePayer.Address.String(),
		bandtesting.Coins100band,
	)
	notBeAssignedReq := types.NewRequest(
		1,
		basicCalldata,
		[]sdk.ValAddress{validators[1].Address},
		1,
		1,
		bandtesting.ParseTime(0),
		"",
		[]types.RawRequest{
			types.NewRawRequest(1, 1, []byte("testdata")),
			types.NewRawRequest(2, 2, []byte("testdata")),
			types.NewRawRequest(3, 3, []byte("testdata")),
		},
		nil,
		0,
		0,
		bandtesting.FeePayer.Address.String(),
		bandtesting.Coins100band,
	)
	alreadyReportAllReq := types.NewRequest(
		1,
		basicCalldata,
		[]sdk.ValAddress{
			validators[0].Address,
			validators[1].Address,
		},
		1,
		1,
		bandtesting.ParseTime(0),
		"",
		[]types.RawRequest{
			types.NewRawRequest(1, 1, []byte("testdata")),
			types.NewRawRequest(2, 2, []byte("testdata")),
			types.NewRawRequest(3, 3, []byte("testdata")),
		},
		nil,
		0,
		0,
		bandtesting.FeePayer.Address.String(),
		bandtesting.Coins100band,
	)
	assignedButReportedReq := types.NewRequest(
		1,
		basicCalldata,
		[]sdk.ValAddress{
			validators[0].Address,
			validators[1].Address,
		},
		1,
		1,
		bandtesting.ParseTime(0),
		"",
		[]types.RawRequest{
			types.NewRawRequest(1, 1, []byte("testdata")),
			types.NewRawRequest(2, 2, []byte("testdata")),
			types.NewRawRequest(3, 3, []byte("testdata")),
		},
		nil,
		0,
		0,
		bandtesting.FeePayer.Address.String(),
		bandtesting.Coins100band,
	)

	k.SetRequest(ctx, types.RequestID(3), assignedButPendingReq)
	k.SetRequest(ctx, types.RequestID(4), notBeAssignedReq)
	k.SetRequest(ctx, types.RequestID(5), alreadyReportAllReq)
	k.SetRequest(ctx, types.RequestID(6), assignedButReportedReq)
	k.SetRequestCount(ctx, 4)
	k.SetRequestLastExpired(ctx, 2)
	k.SetReport(
		ctx,
		5,
		types.NewReport(validators[0].Address, true, []types.RawReport{
			types.NewRawReport(1, 0, []byte("testdata")),
			types.NewRawReport(2, 0, []byte("testdata")),
			types.NewRawReport(3, 0, []byte("testdata")),
		}),
	)
	k.SetReport(
		ctx,
		5,
		types.NewReport(validators[1].Address, true, []types.RawReport{
			types.NewRawReport(1, 0, []byte("testdata")),
			types.NewRawReport(2, 0, []byte("testdata")),
			types.NewRawReport(3, 0, []byte("testdata")),
		}),
	)
	k.SetReport(
		ctx,
		6,
		types.NewReport(validators[0].Address, true, []types.RawReport{
			types.NewRawReport(1, 0, []byte("testdata")),
			types.NewRawReport(2, 0, []byte("testdata")),
			types.NewRawReport(3, 0, []byte("testdata")),
		}),
	)

	r, err := querier.PendingRequests(context.Background(), &types.QueryPendingRequestsRequest{
		ValidatorAddress: sdk.ValAddress(sdk.AccAddress(validators[0].Address)).String(),
	})

	require.Equal(&types.QueryPendingRequestsResponse{RequestIDs: []uint64{3}}, r)
	require.NoError(err)
}

func (suite *KeeperTestSuite) TestRequestVerificationValidation() {
	ctx := suite.ctx
	require := suite.Require()
	k := suite.oracleKeeper
	querier := suite.queryClient

	signReq := func(req *types.QueryRequestVerificationRequest, valAddr sdk.ValAddress) {
		rv := types.NewRequestVerification(
			req.ChainId,
			valAddr,
			types.RequestID(req.RequestId),
			types.ExternalID(req.ExternalId),
			types.DataSourceID(req.DataSourceId),
		)
		sig, err := reporterPrivKey.Sign(rv.GetSignBytes())
		require.NoError(err)
		req.Signature = sig
	}

	unconfirmedReqID := k.GetRequestCount(ctx) + 1

	suite.Run("non-bonded validator rejected on unconfirmed request", func() {
		suite.stakingKeeper.EXPECT().
			Validator(gomock.Any(), validators[0].Address).
			Return(validators[0].Validator, nil).
			Times(1)

		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    unconfirmedReqID,
			ExternalId:   1,
			DataSourceId: 1,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     5,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.Nil(res)
		require.Error(err)
		require.Equal(codes.PermissionDenied, status.Code(err))
		require.Contains(err.Error(), "is not a bonded validator")
	})

	suite.Run("inactive oracle validator rejected on unconfirmed request", func() {
		bondedVal := validators[0].Validator
		bondedVal.Status = stakingtypes.Bonded
		suite.stakingKeeper.EXPECT().
			Validator(gomock.Any(), validators[0].Address).
			Return(bondedVal, nil).
			Times(1)

		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    unconfirmedReqID,
			ExternalId:   1,
			DataSourceId: 1,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     5,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.Nil(res)
		require.Error(err)
		require.Equal(codes.PermissionDenied, status.Code(err))
		require.Contains(err.Error(), "is not an active oracle validator")
	})

	suite.Run("already-assigned validator can still verify existing request if later inactive", func() {
		k.SetRequest(ctx, types.RequestID(1), defaultRequest())
		k.SetRequestCount(ctx, 1)
		k.SetValidatorStatus(ctx, validators[0].Address, types.NewValidatorStatus(false, time.Time{}))
		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    1,
			ExternalId:   1,
			DataSourceId: 1,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     5,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.NoError(err)
		require.NotNil(res)
		require.False(res.IsDelay)
	})

	// Activate and mock bonded for remaining subtests
	suite.setupBondedActiveValidator(validators[0])

	suite.Run("non-existent data source rejected", func() {
		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    1,
			ExternalId:   1,
			DataSourceId: 99999,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     5,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.Nil(res)
		require.Error(err)
		require.Equal(codes.NotFound, status.Code(err))
		require.Contains(err.Error(), "data source with ID 99999 does not exist")
	})

	suite.Run("max delay exceeding cap rejected", func() {
		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    1000,
			ExternalId:   1,
			DataSourceId: 1,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     101,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.Nil(res)
		require.Error(err)
		require.Equal(codes.InvalidArgument, status.Code(err))
		require.Contains(err.Error(), "exceeds maximum allowed")
	})

	suite.Run("request id below request count returns not found", func() {
		k.SetRequestCount(ctx, 10)
		req := &types.QueryRequestVerificationRequest{
			ChainId:      ctx.ChainID(),
			Validator:    validators[0].Address.String(),
			RequestId:    2,
			ExternalId:   1,
			DataSourceId: 1,
			Reporter:     hex.EncodeToString(reporterPubKey.Bytes()),
			MaxDelay:     100,
		}
		signReq(req, validators[0].Address)

		res, err := querier.RequestVerification(context.Background(), req)
		require.Nil(res)
		require.Error(err)
		require.Equal(codes.NotFound, status.Code(err))
		require.Contains(err.Error(), "unable to get request from chain")
	})
}

func (suite *KeeperTestSuite) TestQueryReportersNilExpiration() {
	require := suite.Require()

	authorization, err := codectypes.NewAnyWithValue(
		authz.NewGenericAuthorization(sdk.MsgTypeURL(&types.MsgReportData{})),
	)
	require.NoError(err)

	suite.authzKeeper.EXPECT().
		GranterGrants(gomock.Any(), &authz.QueryGranterGrantsRequest{
			Granter: sdk.AccAddress(validators[2].Address).String(),
		}).
		Return(&authz.QueryGranterGrantsResponse{
			Grants: []*authz.GrantAuthorization{
				{
					Granter:       sdk.AccAddress(validators[2].Address).String(),
					Grantee:       reporterAddr.String(),
					Authorization: authorization,
					Expiration:    nil,
				},
			},
		}, nil).
		Times(1)

	res, err := suite.queryClient.Reporters(context.Background(), &types.QueryReportersRequest{
		ValidatorAddress: validators[2].Address.String(),
	})
	require.NoError(err)
	require.Equal(&types.QueryReportersResponse{
		Reporter: []string{reporterAddr.String()},
	}, res)
}
