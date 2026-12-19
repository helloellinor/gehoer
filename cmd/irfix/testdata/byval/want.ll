; A struct handed over whole: TinyGo passes the value, clang a pointer
; to a copy (byval).
%"color.RGBA" = type { i8, i8, i8, i8 }
%"rl.Vector4" = type { float, float, float, float }

declare void @ClearBackground(ptr byval(%"color.RGBA")) #0
declare void @DrawRectangleRec(ptr byval(%"rl.Vector4"), ptr byval(%"color.RGBA")) #0

define void @main.draw(%"rl.Vector4" %r, %"color.RGBA" %c) {
entry:
  %irfix1 = call ptr @llvm.stacksave.p0()
  %irfix2 = alloca %"color.RGBA"
  store %"color.RGBA" zeroinitializer, ptr %irfix2
  call void @ClearBackground(ptr byval(%"color.RGBA") %irfix2) #0
  call void @llvm.stackrestore.p0(ptr %irfix1)
  %irfix3 = call ptr @llvm.stacksave.p0()
  %irfix4 = alloca %"rl.Vector4"
  store %"rl.Vector4" %r, ptr %irfix4
  %irfix5 = alloca %"color.RGBA"
  store %"color.RGBA" %c, ptr %irfix5
  call void @DrawRectangleRec(ptr byval(%"rl.Vector4") %irfix4, ptr byval(%"color.RGBA") %irfix5)
  call void @llvm.stackrestore.p0(ptr %irfix3)
  ret void
}

attributes #0 = { nounwind }

declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)