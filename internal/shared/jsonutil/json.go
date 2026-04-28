package jsonutil

import "encoding/json"

func MustRawMessage(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
