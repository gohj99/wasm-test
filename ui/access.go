//go:build js && wasm

package ui

import "syscall/js"

const (
	InputClass        = "tool-input-field"
	OutputClass       = "tool-output-field"
	RunButtonClass    = "tool-run-button"
	ClearButtonClass  = "tool-clear-button"
	StatusClass       = "tool-status"
	ToolSelectorClass = "tool-selector"
	ToolOptionClass   = "tool-option"
)

func element(doc js.Value, id string) js.Value {
	return doc.Call("getElementById", id)
}

func Input(doc js.Value) js.Value       { return element(doc, InputID) }
func Output(doc js.Value) js.Value      { return element(doc, OutputID) }
func RunButton(doc js.Value) js.Value   { return element(doc, RunButtonID) }
func ClearButton(doc js.Value) js.Value { return element(doc, ClearButtonID) }
func Status(doc js.Value) js.Value      { return element(doc, StatusID) }

func ReadInput(doc js.Value) string {
	return Input(doc).Get("value").String()
}

func WriteOutput(doc js.Value, value string) {
	Output(doc).Set("textContent", value)
}

func WriteStatus(doc js.Value, value string) {
	Status(doc).Set("textContent", value)
}

func ActiveTool(doc js.Value) string {
	return element(doc, ActiveToolID).Get("textContent").String()
}

func RunCount(doc js.Value) string {
	return element(doc, RunCountID).Get("textContent").String()
}

func DispatchResult(doc js.Value, output, status string) {
	detail := js.Global().Get("Object").New()
	detail.Set("output", output)
	detail.Set("status", status)

	eventInit := js.Global().Get("Object").New()
	eventInit.Set("detail", detail)
	event := js.Global().Get("CustomEvent").New(ResultEventName, eventInit)
	js.Global().Call("dispatchEvent", event)
}
