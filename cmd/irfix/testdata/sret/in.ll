; A struct given back: TinyGo returns the value, clang writes it
; through a pointer the caller hands first (sret), and the caller loads
; it from there under the name the result had.
%"rl.Vec2" = type { float, float }
%"rl.Font" = type { i32, i32, ptr }

declare %"rl.Vec2" @GetMousePosition()
declare %"rl.Vec2" @MeasureTextEx(%"rl.Font", ptr, float, float)

define float @main.width(%"rl.Font" %f, ptr %s, float %z) {
entry:
  %0 = tail call %"rl.Vec2" @GetMousePosition()
  %1 = call %"rl.Vec2" @MeasureTextEx(%"rl.Font" %f, ptr %s, float %z, float %z)
  %2 = call %"rl.Vec2" @GetMousePosition()
  %3 = extractvalue %"rl.Vec2" %1, 0
  ret float %3
}
