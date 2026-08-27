package json

import (
	"bytes"
	"encoding/json"
)

func Format(str string) string {
	var out bytes.Buffer
	err := json.Indent(&out, []byte(str), "", "    ")
	if err != nil {
		return "error"
	}
	return out.String()
}
