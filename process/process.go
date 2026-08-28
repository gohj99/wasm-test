package process

import (
	"fmt"
	"strconv"
	"wasm-test/base64"
	"wasm-test/json"
	"wasm-test/log"
	"wasm-test/some"
)

func Process(tool, input, indent string, sortKeys bool, base64Mode string, trimLines bool) string {
	var logger some.LogInterface = log.Logger{}
	logger.Log(fmt.Sprintf("Process: tool=%q input=%q indent=%q sortKeys=%t base64Mode=%q trimLines=%t", tool, input, indent, sortKeys, base64Mode, trimLines))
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
