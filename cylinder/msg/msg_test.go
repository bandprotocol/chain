package msg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIncreaseRetryPreservesMaxRetry(t *testing.T) {
	req := NewRequest(RequestTypeSubmitSignature, 42, nil, 3)
	require.Equal(t, uint64(0), req.Retry)
	require.Equal(t, uint64(3), req.MaxRetry)

	next := req.IncreaseRetry()
	require.Equal(t, uint64(1), next.Retry)
	require.Equal(t, uint64(3), next.MaxRetry)
	require.Equal(t, req.ID, next.ID)
	require.Equal(t, req.ReqType, next.ReqType)
}
