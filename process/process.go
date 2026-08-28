package process

import (
	"strconv"
	"wasm-test/base64"
	"wasm-test/json"
)

func Process(tool, input, indent string, sortKeys bool, base64Mode string, trimLines bool) string {
	switch tool {
	case "json":
		fJson := json.FJson(input)
		return fJson.Format()
	case "base64":
		switch base64Mode {
		case "encode":
			return base64.Encode(input)
		case "decode":
			return base64.Decode(input)
		}
	case "text":
		return strconv.Itoa(len([]rune(input)))
	}

	return "ok"
}
