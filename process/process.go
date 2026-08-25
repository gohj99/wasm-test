package process

import "wasm-test/base64"

func Process(tool, input, indent string, sortKeys bool, base64Mode string, trimLines bool) string {
	switch tool {
	case "json":
		// TODO
	case "base64":
		return base64.Encode(input)
	}

	return "ok"
}
