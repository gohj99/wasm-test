package json

import (
	"bytes"
	"encoding/json"
)

type FJson string

func (f FJson) Format() string {
	var out bytes.Buffer
	err := json.Indent(&out, []byte(f), "", "    ")
	if err != nil {
		return "error"
	}
	return out.String()
}
