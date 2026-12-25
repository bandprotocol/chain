package emitter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bandprotocol/chain/v3/hooks/common"
	"github.com/bandprotocol/chain/v3/hooks/emitter"
)

func TestEncodeMessage(t *testing.T) {
	script := func(size int) common.JsDict {
		return common.JsDict{"type": "script", "msg": common.JsDict{"name": "os", "code": make([]byte, size)}}
	}
	encode := func(messages ...common.JsDict) ([]byte, map[string]any) {
		value := common.JsDict{"block_height": uint64(9007199254740993), "messages": messages}
		res := emitter.EncodeTestMessage(common.Message{Key: "NEW_TRANSACTION", Value: value})
		require.LessOrEqual(t, len(res), 1_000_000)
		require.Contains(t, string(res), "9007199254740993")
		var decoded map[string]any
		require.NoError(t, json.Unmarshal(res, &decoded))
		return res, decoded
	}

	// a message within the limit is not changed
	messages := []common.JsDict{script(500_000)}
	res, _ := encode(messages...)
	expected, err := json.Marshal(common.JsDict{"block_height": uint64(9007199254740993), "messages": messages})
	require.NoError(t, err)
	require.Equal(t, expected, res)

	// only long strings are left out of a message over the limit
	_, decoded := encode(script(400_000), script(400_000), script(3))
	code := func(i int) any {
		return decoded["messages"].([]any)[i].(map[string]any)["msg"].(map[string]any)["code"]
	}
	require.Len(t, decoded["messages"], 3)
	require.Equal(t, "", code(0))
	require.Equal(t, "", code(1))
	require.Equal(t, "AAAA", code(2))

	// the details are left out if there are still too many of them
	messages = nil
	for range 200 {
		messages = append(messages, script(7_000))
	}
	_, decoded = encode(messages...)
	require.Equal(t, []any{map[string]any{"type": "", "msg": map[string]any{}}}, decoded["messages"])
}
