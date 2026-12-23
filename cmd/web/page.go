//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"
)

var (
	window = js.Global()
	doc    = window.Get("document")
)

func el(id string) js.Value         { return doc.Call("getElementById", id) }
func find(sel string) js.Value      { return doc.Call("querySelector", sel) }
func show(id string, yes bool)      { el(id).Set("hidden", !yes) }
func style(e js.Value, k, v string) { e.Get("style").Call("setProperty", k, v) }
func on(e js.Value, name string, f func(js.Value)) {
	e.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any { f(a[0]); return nil }))
}
func click(id string, f func()) { on(el(id), "click", func(js.Value) { f() }) }

// Whatever has been shown last, so that the page is only touched when something changes.
var shown = map[string]string{}

func html(id, text string) {
	if shown[id] != text {
		shown[id] = text
		el(id).Set("innerHTML", text)
	}
}
func set(sel, k, v string) {
	if key := sel + k; shown[key] != v {
		shown[key] = v
		style(find(sel), k, v)
	}
}
func class(id, name string, yes bool) {
	v := strconv.FormatBool(yes)
	if key := id + "." + name; shown[key] != v {
		shown[key] = v
		el(id).Get("classList").Call("toggle", name, yes)
	}
}
func num(x float64) string { return strconv.FormatFloat(x, 'f', 3, 64) }

// What is remembered between visits. Some browsers do not allow it, and then everything still works.
func load(key string) (out string) {
	defer func() { _ = recover() }()
	if v := window.Get("localStorage").Call("getItem", "noodles-bold."+key); v.Type() == js.TypeString {
		return v.String()
	}
	return ""
}
func save(key, value string) {
	defer func() { _ = recover() }()
	window.Get("localStorage").Call("setItem", "noodles-bold."+key, value)
}
func loadNumber(key string, otherwise float64) float64 {
	if x, err := strconv.ParseFloat(load(key), 64); err == nil {
		return x
	}
	return otherwise
}
