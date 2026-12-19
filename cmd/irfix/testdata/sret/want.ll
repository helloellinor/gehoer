; A struct given back: TinyGo returns the value, clang writes it
; through a pointer the caller hands first (sret), and the caller loads
; it from there under the name the result had.
%"rl.Vec2" = type { float, float }
%"rl.Font" = type { i32, i32, ptr }

declare void @GetMousePosition(ptr sret(%"rl.Vec2"))
declare void @MeasureTextEx(ptr sret(%"rl.Vec2"), ptr byval(%"rl.Font"), ptr, float, float)

define float @main.width(%"rl.Font" %f, ptr %s, float %z) {
entry:
  %irfix1 = call ptr @llvm.stacksave.p0()
  %irfix2 = alloca %"rl.Vec2"
  tail call void @GetMousePosition(ptr sret(%"rl.Vec2") %irfix2)
  %0 = load %"rl.Vec2", ptr %irfix2
  call void @llvm.stackrestore.p0(ptr %irfix1)
  %irfix3 = call ptr @llvm.stacksave.p0()
  %irfix4 = alloca %"rl.Vec2"
  %irfix5 = alloca %"rl.Font"
  store %"rl.Font" %f, ptr %irfix5
  call void @MeasureTextEx(ptr sret(%"rl.Vec2") %irfix4, ptr byval(%"rl.Font") %irfix5, ptr %s, float %z, float %z)
  %1 = load %"rl.Vec2", ptr %irfix4
  call void @llvm.stackrestore.p0(ptr %irfix3)
  %irfix6 = call ptr @llvm.stacksave.p0()
  %irfix7 = alloca %"rl.Vec2"
  call void @GetMousePosition(ptr sret(%"rl.Vec2") %irfix7)
  %2 = load %"rl.Vec2", ptr %irfix7
  call void @llvm.stackrestore.p0(ptr %irfix6)
  %3 = extractvalue %"rl.Vec2" %1, 0
  ret float %3
}

declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)