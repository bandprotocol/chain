package querier

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	sdk "github.com/cosmos/cosmos-sdk/types/grpc"
)

const defaultQueryTimeout = 30 * time.Second

type QueryFunction[I, O any] func(ctx context.Context, in *I, opts ...grpc.CallOption) (*O, error)

type responseWithBlockHeight[T any] struct {
	response    *T
	blockHeight int64
}

func getResponseWithBlockHeight[I, O any](
	f QueryFunction[I, O],
	in *I,
	opts ...grpc.CallOption,
) (*responseWithBlockHeight[O], error) {
	var header metadata.MD

	ctx, cancel := context.WithTimeout(context.Background(), defaultQueryTimeout)
	defer cancel()

	opts = append(opts, grpc.Header(&header))
	resp, err := f(ctx, in, opts...)
	if err != nil {
		return nil, err
	}

	blockHeightArr := header.Get(sdk.GRPCBlockHeightHeader)
	if len(blockHeightArr) == 0 {
		return nil, fmt.Errorf("block height not found in header")
	}

	blockHeight, err := strconv.ParseInt(blockHeightArr[0], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse block height with error: %v", err)
	}

	return &responseWithBlockHeight[O]{resp, blockHeight}, nil
}

func getResponseWithBlockHeightToChannel[I, O any](
	resultCh chan *responseWithBlockHeight[O],
	errorCh chan error,
	f QueryFunction[I, O],
	in *I,
	opts ...grpc.CallOption,
) {
	resp, err := getResponseWithBlockHeight(f, in, opts...)
	if err != nil {
		errorCh <- err
		return
	}

	resultCh <- resp
}

func getMaxBlockHeightResponse[I, O any](
	fs []QueryFunction[I, O],
	in *I,
	maxBlockHeight *atomic.Int64,
	opts ...grpc.CallOption,
) (*O, error) {
	resultCh := make(chan *responseWithBlockHeight[O], len(fs))
	errorCh := make(chan error, len(fs))

	for _, f := range fs {
		go getResponseWithBlockHeightToChannel(resultCh, errorCh, f, in, opts...)
	}

	var resp *O
	var localMaxBlockHeight int64
	var err error
	timer := time.NewTimer(defaultQueryTimeout)
	defer timer.Stop()

loop:
	for range fs {
		select {
		case r := <-resultCh:
			if r.blockHeight <= localMaxBlockHeight {
				continue
			}

			resp = r.response
			localMaxBlockHeight = r.blockHeight
		case err = <-errorCh:
			continue
		case <-timer.C:
			if err == nil {
				err = fmt.Errorf("query timed out after %s", defaultQueryTimeout)
			}
			break loop
		}
	}

	if resp != nil {
		for {
			prev := maxBlockHeight.Load()
			if localMaxBlockHeight < prev {
				return nil, fmt.Errorf("block height is lower than latest max block height")
			}
			if maxBlockHeight.CompareAndSwap(prev, localMaxBlockHeight) {
				break
			}
		}
		return resp, nil
	}

	if err == nil {
		return nil, fmt.Errorf("no response received")
	}

	return nil, err
}
