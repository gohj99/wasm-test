//go:build js && wasm

package ai

import (
	"syscall/js"
	"wasm-test/ui"
)

type Message struct {
	Role    string
	Content string
	ModelID string
}

type Request struct {
	ModelID string
	Prompt  string
}

type Completion struct {
	RequestedModelID string
	ModelID          string
	Prompt           string
	Response         string
}

type Action struct {
	Name     string
	ModelID  string
	Message  string
	Cached   bool
	Progress float64
}

type Failure struct {
	RequestedModelID string
	ModelID          string
	Prompt           string
	Message          string
}

type Callbacks struct {
	OnRequest    func(Request)
	OnCompletion func(Completion)
	OnAction     func(Action)
	OnError      func(Failure)
}

// Bridge owns the JavaScript listeners and stores complete conversation turns.
// Token streaming remains in JavaScript; only complete messages cross into Go.
type Bridge struct {
	Messages []Message
	handlers []js.Func
}

func (b *Bridge) Conversation() []Message {
	messages := make([]Message, len(b.Messages))
	copy(messages, b.Messages)
	return messages
}

func Register(target js.Value, callbacks Callbacks) *Bridge {
	bridge := &Bridge{}
	bridge.listen(target, ui.AIRequestEventName, func(detail js.Value) {
		request := Request{
			ModelID: stringField(detail, "modelID"),
			Prompt:  stringField(detail, "prompt"),
		}
		bridge.Messages = append(bridge.Messages, Message{
			Role: "user", Content: request.Prompt, ModelID: request.ModelID,
		})
		if callbacks.OnRequest != nil {
			callbacks.OnRequest(request)
		}
	})

	bridge.listen(target, ui.AICompleteEventName, func(detail js.Value) {
		completion := Completion{
			RequestedModelID: stringField(detail, "requestedModelID"),
			ModelID:          stringField(detail, "modelID"),
			Prompt:           stringField(detail, "prompt"),
			Response:         stringField(detail, "response"),
		}
		bridge.Messages = append(bridge.Messages, Message{
			Role: "assistant", Content: completion.Response, ModelID: completion.ModelID,
		})
		if callbacks.OnCompletion != nil {
			callbacks.OnCompletion(completion)
		}
	})

	bridge.listen(target, ui.AIActionEventName, func(detail js.Value) {
		if callbacks.OnAction == nil {
			return
		}
		callbacks.OnAction(Action{
			Name:     stringField(detail, "name"),
			ModelID:  stringField(detail, "modelID"),
			Message:  stringField(detail, "message"),
			Cached:   boolField(detail, "cached"),
			Progress: numberField(detail, "progress"),
		})
	})

	bridge.listen(target, ui.AIErrorEventName, func(detail js.Value) {
		if callbacks.OnError == nil {
			return
		}
		callbacks.OnError(Failure{
			RequestedModelID: stringField(detail, "requestedModelID"),
			ModelID:          stringField(detail, "modelID"),
			Prompt:           stringField(detail, "prompt"),
			Message:          stringField(detail, "message"),
		})
	})

	return bridge
}

func (b *Bridge) listen(target js.Value, eventName string, callback func(js.Value)) {
	handler := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			callback(args[0].Get("detail"))
		}
		return nil
	})
	b.handlers = append(b.handlers, handler)
	target.Call("addEventListener", eventName, handler)
}

func stringField(value js.Value, name string) string {
	field := value.Get(name)
	if field.Type() != js.TypeString {
		return ""
	}
	return field.String()
}

func boolField(value js.Value, name string) bool {
	field := value.Get(name)
	return field.Type() == js.TypeBoolean && field.Bool()
}

func numberField(value js.Value, name string) float64 {
	field := value.Get(name)
	if field.Type() != js.TypeNumber {
		return 0
	}
	return field.Float()
}
