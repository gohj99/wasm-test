package process

func Process(tool, input, indent string, sortKeys bool, base64Mode string, trimLines bool) string {
	switch tool {
	case "json":
		// TODO
	case "base64":
		return base64Encode(input)
	}

	return "ok"
}

func base64Encode(input string) string {

	return "ok"
}
