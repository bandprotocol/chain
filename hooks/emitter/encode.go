package emitter

import (
	"bytes"
	"encoding/json"

	"github.com/bandprotocol/chain/v3/hooks/common"
)

const (
	// maxMessageSize is the maximum size of a published message, below the default limit of Kafka (1 MiB).
	maxMessageSize = 1_000_000
	// maxStringSize is the maximum size of the strings that are kept in a message over maxMessageSize.
	maxStringSize = 10_000
)

// encodeMessage encodes the value of the message. Long strings, such as the code of an oracle script, are left empty
// if the message is too large to be published.
func encodeMessage(msg common.Message) []byte {
	res, _ := json.Marshal(msg.Value) // Error must always be nil.
	if len(res) <= maxMessageSize {
		return res
	}

	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(res))
	decoder.UseNumber()
	_ = decoder.Decode(&value) // Error must always be nil.

	res, _ = json.Marshal(removeLongStrings(value))
	if len(res) <= maxMessageSize {
		return res
	}

	// there are too many values, so leave out the details
	if _, ok := value["messages"]; ok {
		value["messages"] = []common.JsDict{{"type": "", "msg": common.JsDict{}}}
	}
	if _, ok := value["content"]; ok {
		value["content"] = nil
	}
	res, _ = json.Marshal(value)
	return res
}

// removeLongStrings replaces the strings that are longer than maxStringSize with empty strings.
func removeLongStrings(value any) any {
	switch value := value.(type) {
	case string:
		if len(value) > maxStringSize {
			return ""
		}
	case []any:
		for i := range value {
			value[i] = removeLongStrings(value[i])
		}
	case map[string]any:
		for key := range value {
			value[key] = removeLongStrings(value[key])
		}
	}
	return value
}
