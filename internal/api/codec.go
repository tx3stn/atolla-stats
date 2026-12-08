package api

import (
	"encoding/json/v2"
	"fmt"

	"github.com/oapi-codegen/runtime"
)

// jsonCodec decodes request bodies with encoding/json/v2 so they match openapi.yaml
// exactly. Names are case-sensitive, and it rejects unknown names, duplicate names and
// anything after the value.
type jsonCodec struct {
	runtime.StdJSONCodec
}

func (jsonCodec) Unmarshal(data []byte, v any) error {
	if err := json.Unmarshal(data, v, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}

	return nil
}

//nolint:gochecknoinits
func init() {
	runtime.SetJSONCodec(jsonCodec{})
}
