//go:build tinyweb

package funnel

// The mark goes to the page through C, done in JavaScript by
// Emscripten (web/wasm/glue.c). The name goes as Go bytes with a
// closing nought, as internal/files does: no C malloc in TinyGo.

/*
void gehoer_funnel(const char *event, int value);
*/
import "C"

import "unsafe"

func mark(event string, value int) {
	b := append([]byte(event), 0)
	C.gehoer_funnel((*C.char)(unsafe.Pointer(&b[0])), C.int(value))
}
