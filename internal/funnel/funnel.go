// Package funnel marks where a player has come in the game, so the
// page «Fråfall» can show where players stop (Sak 240). Only the web
// build sends the marks (web/wasm/funnel.js); elsewhere they are
// dropped.
package funnel

// Mark tells of an event: a name of small letters and _, at most one
// «:» with more after it («screen:home»), and a number.
func Mark(event string, value int) { mark(event, value) }
