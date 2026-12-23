package yoda

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	"cosmossdk.io/log"

	"github.com/bandprotocol/chain/v3/pkg/filecache"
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
