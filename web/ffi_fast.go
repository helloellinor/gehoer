//go:build js

// This file is copied into a copy of wasm-ffi-go (the bridge between Go and
// raylib in the web build) by bake-assets.sh, in place of five of its own
// functions. Theirs fetched a fresh JavaScript object for every copy into or
// out of raylib's memory, and named JavaScript functions by string on every
// call; on a phone the finalizers for those objects alone took a fifth of
// each frame. These go through one fixed buffer and a small helper instead,
// and make no new JavaScript objects.

package wasm

import (
	"math"
	"reflect"
	"syscall/js"
	"unsafe"
)

var (
	malloc = Module.Get("_malloc")
	free   = Module.Get("_free")

	// scratch is a buffer on the JavaScript side that every copy goes
	// through; inn and ut move it into and out of raylib's memory.
	scratch    js.Value
	scratchLen int
	inn        = js.Global().Get("Function").New("m", "s", "a", "n", "m.HEAPU8.set(s.subarray(0, n), a)")
	out        = js.Global().Get("Function").New("m", "s", "a", "n", "s.set(m.HEAPU8.subarray(a, a + n))")
)

func scratchFor(n int) js.Value {
	if n > scratchLen {
		scratchLen = max(n, 2*scratchLen, 4096)
		scratch = js.Global().Get("Uint8Array").New(scratchLen)
	}
	return scratch
}

func Malloc(size uintptr) Pointer { return Pointer(malloc.Invoke(size).Int()) }

func Free(addrs ...Pointer) {
	for _, addr := range addrs {
		free.Invoke(addr)
	}
}

// copyToWASM copies bytes into raylib's memory.
func copyToWASM(data []byte) Pointer {
	address := Malloc(uintptr(max(len(data), 1)))
	if len(data) > 0 {
		s := scratchFor(len(data))
		js.CopyBytesToJS(s, data)
		inn.Invoke(Module, s, address, len(data))
	}
	return address
}

// ReadFromWASM reads bytes out of raylib's memory.
func ReadFromWASM(addr Pointer, size uintptr) []byte {
	data := make([]byte, size)
	if size > 0 {
		s := scratchFor(int(size))
		out.Invoke(Module, s, addr, int(size))
		js.CopyBytesToGo(data, s)
	}
	return data
}

// ToCharPointer copies a string into raylib's memory as a C string.
func ToCharPointer(s string) Pointer {
	b := make([]byte, len(s)+1) // with the closing zero
	copy(b, s)
	return copyToWASM(b)
}

// Call makes a call into raylib in one crossing. Everything the call needs
// in raylib's memory (structs, strings, lists) is packed into one buffer
// in Go; gehoerKall (web/index.html) reads that buffer straight out of Go's
// memory, copies it into a fixed area of raylib's (arena), calls the
// function with the addresses in that area, and copies a struct answer back
// into Go's memory. Go never moves what it has allocated, so the addresses
// hold for the length of the call. The original made a JavaScript call for
// each allocation, copy and release: on a phone a large share of a frame.
//
// Nothing is left to free: the area is reused by the next call.

// Bytes is a list passed by address: its bytes go into the area.
type Bytes []byte

// pakka is a struct passed by address (Struct).
type unpacked []byte

// Struct passes a struct by address.
func Struct[T any](t T) unpacked { return unpacked(StructToBytes(t)) }

var (
	calls    = js.Global().Get("gehoerKall")
	arena    Pointer
	arenaLen int
	pack     []byte
	argBuf   []any
	callBuf  []any  // the call's own arguments, kept from call to call
	offBuf   []int  // where each argument lies in the area, likewise
	retBuf   []byte // a struct answer: read at once (ReadStruct), so reused
	zeros    [64]byte
)

func align8(n int) int { return (n + 7) &^ 7 }

func (fn Function) Call(inputs ...any) (ReturnValue, []Pointer) {
	wasmFunc, ok := funcsCache[fn.Name]
	if !ok {
		Panic("Function was not registered")
	}
	retN := 0
	if fn.Returns == reflect.Struct {
		retN = int(fn.ReturnSize)
	}
	// lay out the area: the answer first, then each argument in turn
	// nothing here makes new memory each call: on a phone the garbage of
	// thousands of calls a second was collected in pauses that dropped frames
	pack = pack[:0]
	for n := align8(retN); n > 0; n -= min(n, len(zeros)) {
		pack = append(pack, zeros[:min(n, len(zeros))]...)
	}
	args := argBuf[:0]
	place := func(b []byte, zero bool) int {
		at := len(pack)
		pack = append(pack, b...)
		if zero {
			pack = append(pack, 0)
		}
		for len(pack)%8 != 0 {
			pack = append(pack, 0)
		}
		return at
	}
	offsets := offBuf[:0]
	var back []copyBack // pointers to structs: copied back after the call
	for _, in := range inputs {
		switch v := in.(type) {
		case unpacked:
			offsets = append(offsets, place(v, false))
		case Bytes:
			offsets = append(offsets, place(v, false))
		case string:
			at := len(pack)
			pack = append(pack, v...) // a string's bytes, with no copy made first
			place(nil, true)          // its closing zero, and the padding
			offsets = append(offsets, at)
		default:
			// a pointer to a struct (an *Image to draw into, say): its
			// bytes go into the area, and come back changed after the call
			if rv := reflect.ValueOf(in); rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() == reflect.Struct {
				b := unsafe.Slice((*byte)(rv.UnsafePointer()), rv.Elem().Type().Size())
				at := place(b, false)
				offsets = append(offsets, at)
				back = append(back, copyBack{at, b})
				continue
			}
			offsets = append(offsets, -1)
		}
	}
	if len(pack) > arenaLen {
		if arena != 0 {
			Free(arena)
		}
		arenaLen = max(len(pack), 2*arenaLen, 1<<16)
		arena = Malloc(uintptr(arenaLen))
	}
	if retN > 0 {
		args = append(args, arena)
	}
	for i, in := range inputs {
		if offsets[i] >= 0 {
			args = append(args, arena+Pointer(offsets[i]))
		} else {
			args = append(args, in)
		}
	}
	var packPtr uintptr
	if len(pack) > 0 {
		packPtr = uintptr(unsafe.Pointer(&pack[0]))
	}
	// what comes back is copied over the packed buffer: the answer at its
	// start, the structs pointed to where they were packed
	backN := retN
	for _, t := range back {
		backN = max(backN, t.at+len(t.b))
	}
	var backPtr uintptr
	if backN > 0 {
		backPtr = packPtr
	}
	noteCall(fn.Name, inputs)
	call := append(callBuf[:0],
		wasmFunc, packPtr, len(pack), arena, backPtr, backN)
	call = append(call, args...)
	retval := calls.Invoke(call...)
	clear(call) // let go of the arguments
	callBuf, argBuf, offBuf = call[:0], args[:0], offsets[:0]
	for _, t := range back {
		copy(t.b, pack[t.at:])
	}
	switch fn.Returns {
	case reflect.Invalid:
		return nil, nil
	case reflect.Struct:
		retBuf = append(retBuf[:0], pack[:retN]...)
		return retBuf, nil
	case reflect.String:
		return CharPointerToString(0), nil
	}
	return retval, nil
}

// copyBack is a struct pointed to by an argument: where it lies in the
// packed buffer, and its own bytes to copy the result back into.
type copyBack struct {
	at int
	b  []byte
}

// Fingerprint is a fingerprint (FNV-1a) of every call into raylib since it
// was last set to its start (FingerprintStart): the same calls with the same
// arguments, the same picture. internal/game/loop_js.go compares frames by it.
var Fingerprint uint64 = FingerprintStart

const FingerprintStart = 14695981039346656037

// Merk mixes b into the fingerprint.
func Merk(b []byte) {
	h := Fingerprint
	for _, c := range b {
		h = (h ^ uint64(c)) * 1099511628211
	}
	Fingerprint = h
}

// noteNumber mixes one number into the fingerprint.
func noteNumber(v uint64) {
	Fingerprint = (Fingerprint ^ v) * 1099511628211
}

// CallCount counts the calls into raylib, for measuring (gehoerStode)
var CallCount int

// noteCall mixes a call into the fingerprint: its name, the packed
// buffer (structs, strings, lists) and the plain numbers.
func noteCall(name string, inputs []any) {
	CallCount++
	Merk(unsafe.Slice(unsafe.StringData(name), len(name)))
	Merk(pack)
	for _, in := range inputs {
		switch v := in.(type) {
		case float32:
			noteNumber(uint64(math.Float32bits(v)))
		case float64:
			noteNumber(math.Float64bits(v))
		case int32:
			noteNumber(uint64(v))
		case uint32:
			noteNumber(uint64(v))
		case int:
			noteNumber(uint64(v))
		case uint8:
			noteNumber(uint64(v))
		case bool:
			if v {
				noteNumber(1)
			} else {
				noteNumber(2)
			}
		}
	}
}

// FrameTime is when the frame being drawn began, in milliseconds on the
// page's clock (performance.now): the time the browser hands each frame.
// 0 before the first.
var FrameTime float64

// SetMainLoop calls frame once a frame, as the browser paces it, and keeps
// the time the browser gives the frame (GetTime in web/rlgl_extra.go).
func SetMainLoop(frame func()) {
	// the page's own (gehoerNesteRamme, web/index.js) lets a resting game
	// sleep between frames; requestAnimationFrame where there is none
	raf := js.Global().Get("gehoerNesteRamme")
	if raf.Type() != js.TypeFunction {
		raf = js.Global().Get("requestAnimationFrame")
	}
	var loop js.Func
	loop = js.FuncOf(func(_ js.Value, args []js.Value) any {
		FrameTime = args[0].Float()
		frame()
		raf.Invoke(loop)
		return nil
	})
	raf.Invoke(loop)
}
