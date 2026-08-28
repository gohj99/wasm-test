//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"
	"wasm-test/ai"
	"wasm-test/alpinejs"
	"wasm-test/log"
	"wasm-test/process"
	"wasm-test/ui"
)

var aiBridge *ai.Bridge

func main() {
	fmt.Println("Go Wasm started")

	document := js.Global().Get("document")

	alpinejs.InitAlpine(document)
	ui.Init(document)
	importJS(document)

	runHandler := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}

		event := args[0]
		detail := event.Get("detail")

		tool := detail.Get("tool").String()
		input := detail.Get("input").String()
		options := detail.Get("options")

		indent := options.Get("indent").String()
		sortKeys := options.Get("sortKeys").Bool()
		base64Mode := options.Get("base64Mode").String()
		trimLines := options.Get("trimLines").Bool()

		fmt.Println("tool:", tool)
		fmt.Println("input:", input)
		fmt.Println("indent:", indent)
		fmt.Println("sortKeys:", sortKeys)
		fmt.Println("base64Mode:", base64Mode)
		fmt.Println("trimLines:", trimLines)

		ui.WriteStatus(document, "Running...")

		// 失败处理
		defer func() {
			if err := recover(); err != nil {
				ui.DispatchResult(document, err.(string), "Error")
			}
		}()

		// 这里调用你自己的核心处理逻辑
		output := process.Process(tool, input, indent, sortKeys, base64Mode, trimLines)

		ui.DispatchResult(document, output, "Complete")

		return nil
	})

	document.Call(
		"addEventListener",
		ui.RunEventName,
		runHandler,
	)

	// AI inference stays in JavaScript/WebGPU. Go receives complete user and
	// assistant messages plus coarse runtime actions through this bridge.
	aiBridge = ai.Register(js.Global(), ai.Callbacks{
		OnRequest: func(request ai.Request) {
			log.GetAIHandler().OnRequest(request)
			fmt.Println("AI request:", request.ModelID, request.Prompt)
		},
		OnCompletion: func(completion ai.Completion) {
			log.GetAIHandler().OnCompletion(completion)
			fmt.Println("AI completion:", completion.ModelID, completion.Response)
		},
		OnAction: func(action ai.Action) {
			log.GetAIHandler().OnAction(action)
			fmt.Println("AI action:", action.Name, action.ModelID, action.Message)
		},
		OnError: func(failure ai.Failure) {
			log.GetAIHandler().OnError(failure)
			fmt.Println("AI error:", failure.ModelID, failure.Message)
		},
	})

	select {}
}
