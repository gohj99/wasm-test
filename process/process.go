package process

import "wasm-test/base64"

func Process(tool, input, indent string, sortKeys bool, base64Mode string, trimLines bool) string {
	switch tool {
	case "json":
		// TODO
	case "base64":
		switch base64Mode {
		case "encode":
			return base64.Encode(input)
		case "decode":
			return base64.Decode(input)
		}
	}

	return "ok"
}
