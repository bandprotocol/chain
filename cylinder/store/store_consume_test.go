package store_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	dbm "github.com/cometbft/cometbft-db"

	"github.com/bandprotocol/chain/v3/cylinder/store"
	"github.com/bandprotocol/chain/v3/pkg/tss"
	"github.com/bandprotocol/chain/v3/x/tss/types"
)

func TestConsumeDEAtomicSingleUse(t *testing.T) {
	s := store.NewStore(dbm.NewMemDB())
	pubDE := types.DE{
		PubD: tss.Point([]byte("pubD-test-point-33-bytes-padding!")),
		PubE: tss.Point([]byte("pubE-test-point-33-bytes-padding!")),
	}
	privDE := store.DE{
		PubDE: pubDE,
		PrivD: tss.Scalar([]byte("privD-secret-scalar-32-bytes-pad")),
		PrivE: tss.Scalar([]byte("privE-secret-scalar-32-bytes-pad")),
	}
	require.NoError(t, s.SetDE(privDE))

	const workers = 16
	var okCount int32
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := s.ConsumeDE(pubDE)
			if err == nil {
				require.Equal(t, privDE, got)
				atomic.AddInt32(&okCount, 1)
			}
		}()
	}

	close(start)
	wg.Wait()

	require.Equal(t, int32(1), okCount)
	require.False(t, s.HasDE(pubDE))
}

func TestRemoveDEReportsPresence(t *testing.T) {
	s := store.NewStore(dbm.NewMemDB())
	pubDE := types.DE{
		PubD: tss.Point([]byte("pubD-test-point-33-bytes-padding!")),
		PubE: tss.Point([]byte("pubE-test-point-33-bytes-padding!")),
	}
	privDE := store.DE{
		PubDE: pubDE,
		PrivD: tss.Scalar([]byte("privD-secret-scalar-32-bytes-pad")),
		PrivE: tss.Scalar([]byte("privE-secret-scalar-32-bytes-pad")),
	}
	require.NoError(t, s.SetDE(privDE))

	removed, err := s.RemoveDE(pubDE)
	require.NoError(t, err)
	require.True(t, removed)

	// Removing an already-consumed/deleted DE must return false so metrics are not double-decremented.
	removed, err = s.RemoveDE(pubDE)
	require.NoError(t, err)
	require.False(t, removed)
}
