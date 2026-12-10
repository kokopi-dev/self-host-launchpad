package helpers

import "encoding/json"

func JsonModelEncode[T any](rawJSON []byte, model *T) error {
	return json.Unmarshal(rawJSON, model)
}

func JsonModelDecode[T any](model T) ([]byte, error) {
	return json.MarshalIndent(model, "", "  ")
}
