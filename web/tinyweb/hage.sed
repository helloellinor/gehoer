# TinyGo's IR, for package-tinyweb.sh: the Go heap in a piece of its own
# (gehoer_go_heap_base in web/tinyweb/tinyweb.c), its end where that
# ends, and never grown: Emscripten's malloc has the memory after it
s/@__heap_base\([^A-Za-z0-9_]\)/@gehoer_go_heap_base\1/g
s/@__heap_base$/@gehoer_go_heap_base/
s/name: "__heap_base"/name: "gehoer_go_heap_base"/
s/name: "llvm\.wasm\.memory\.size\.i32"/name: "gehoer_go_heap_pages"/
s/name: "llvm\.wasm\.memory\.grow\.i32"/name: "gehoer_go_heap_grow"/
# the stack's top: TinyGo has it at the globals' start, as when the
# stack lies first; Emscripten lays it after the data, to __stack_high
s/@__global_base\([^A-Za-z0-9_]\)/@__stack_high\1/g
s/@__global_base$/@__stack_high/
s/name: "__global_base"/name: "__stack_high"/
s/@llvm\.wasm\.memory\.size\.i32(/@gehoer_go_heap_pages(/g
s/@llvm\.wasm\.memory\.grow\.i32(/@gehoer_go_heap_grow(/g
