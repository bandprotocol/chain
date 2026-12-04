package yoda

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"cosmossdk.io/log"

	"github.com/bandprotocol/chain/v3/pkg/filecache"
	"github.com/bandprotocol/chain/v3/x/oracle/types"
)

func TestGetExecutableShortContentNoPanic(t *testing.T) {
	dir := t.TempDir()
	fc := filecache.New(dir)

	shortData := []byte("#!/bin/sh\necho 1")
	require.Less(t, len(shortData), 32)
	hash := fc.AddFile(shortData)
	sum := sha256.Sum256(shortData)
	require.Equal(t, hex.EncodeToString(sum[:]), hash)

	c := &Context{
		fileCache: fc,
	}
	allowLevel, err := log.ParseLogLevel("debug")
	require.NoError(t, err)
	l := NewLogger(allowLevel)

	var got []byte
	require.NotPanics(t, func() {
		got, err = GetExecutable(c, l, hash)
	})
	require.NoError(t, err)
	require.Equal(t, shortData, got)
}

func TestLoggerDoesNotExpandUntrustedEmojiArgs(t *testing.T) {
	allowLevel, err := log.ParseLogLevel("debug")
	require.NoError(t, err)
	l := NewLogger(allowLevel)
	c := &Context{}
	require.NotPanics(t, func() {
		l.Debug(":balloon: output: %q", ":a:b:c:d:e:f:g:h:i:j:k:l:m:n:o:p:")
		l.Info(":rocket: output: %s", ":skull:")
		l.Error(":warning: err: %s", c, ":exploding_head:")
	})
}

func TestPendingRequestsConcurrency(t *testing.T) {
	c := &Context{
		pendingRequests: make(map[types.RequestID]bool),
	}

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		id := types.RequestID(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.setPendingRequest(id)
			_ = c.isPendingRequest(id)
			c.deletePendingRequest(id)
		}()
	}
	wg.Wait()
	require.False(t, c.isPendingRequest(1))
}
