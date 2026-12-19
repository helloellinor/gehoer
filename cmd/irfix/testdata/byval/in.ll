; A struct handed over whole: TinyGo passes the value, clang a pointer
; to a copy (byval).
%"color.RGBA" = type { i8, i8, i8, i8 }
%"rl.Vector4" = type { float, float, float, float }

declare void @ClearBackground(%"color.RGBA") #0
declare void @DrawRectangleRec(%"rl.Vector4", %"color.RGBA") #0

define void @main.draw(%"rl.Vector4" %r, %"color.RGBA" %c) {
entry:
  call void @ClearBackground(%"color.RGBA" zeroinitializer) #0
  call void @DrawRectangleRec(%"rl.Vector4" %r, %"color.RGBA" %c)
  ret void
}

attributes #0 = { nounwind }
