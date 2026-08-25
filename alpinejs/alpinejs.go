//go:build js && wasm

package alpinejs

import (
	_ "embed"
	"syscall/js"
)

//go:embed alpinejs@3.16.2.js
var alpineJsContent string

func InitAlpine(doc js.Value) {
	alpinejs := doc.Call("createElement", "script")
	alpinejs.Set("type", "text/javascript")
	alpinejs.Set("text", alpineJsContent)
	doc.Get("head").Call("appendChild", alpinejs)
}
