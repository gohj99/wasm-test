package log

import (
	"syscall/js"
	"wasm-test/ai"
)

type Logger struct{}

func (m Logger) Log(msg string) {
	js.Global().Call("saveLog",
		"AI request:"+msg,
		"INFO",
	)
}

type AIHandler struct{}

type AiLogHandler interface {
	OnRequest(request ai.Request)
	OnCompletion(completion ai.Completion)
	OnAction(action ai.Action)
	OnError(failure ai.Failure)
}

func (h AIHandler) OnRequest(request ai.Request) {
	js.Global().Call("saveLog",
		"AI request:"+request.ModelID+request.Prompt,
		"INFO",
	)
}

func (h AIHandler) OnCompletion(completion ai.Completion) {
	js.Global().Call("saveLog",
		"AI completion:"+completion.ModelID+completion.Response,
		"INFO",
	)
}

func (h AIHandler) OnAction(action ai.Action) {
	js.Global().Call("saveLog",
		"AI action:"+action.Name+action.ModelID+action.Message,
		"INFO",
	)
}

func (h AIHandler) OnError(failure ai.Failure) {
	js.Global().Call("saveLog",
		"AI error:"+failure.ModelID+failure.Message,
		"ERROR",
	)
}

func GetAIHandler() AiLogHandler {
	return AIHandler{}
}

/*func GetLogHandler() process.logInterface {
	return Logger{}
}*/
