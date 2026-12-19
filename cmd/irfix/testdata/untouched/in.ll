; Nothing here to mend: a C function clang declares alike, one with
; varargs, one clang does not know, an intrinsic, and Go's own. The
; module comes out as it went in, with no stacksave declared.
%"rl.Vec2" = type { float, float }

@msg = constant [3 x i8] c"hi\00"

declare float @GetFrameTime()
declare void @TraceLog(i32, ptr, ...)
declare void @NotInTruth(%"rl.Vec2")
declare void @llvm.memset.p0.i32(ptr, i8, i32, i1 immarg)
declare %"rl.Vec2" @"main.helper"(%"rl.Vec2")

define float @main.f(%"rl.Vec2" %v, ptr %p) {
entry:
  %0 = call float @GetFrameTime()
  call void (i32, ptr, ...) @TraceLog(i32 3, ptr @msg, i32 1)
  call void @NotInTruth(%"rl.Vec2" %v)
  call void @llvm.memset.p0.i32(ptr %p, i8 0, i32 8, i1 false)
  %1 = call %"rl.Vec2" @"main.helper"(%"rl.Vec2" %v)
  ret float %0
}
