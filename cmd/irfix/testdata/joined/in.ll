; A small struct split by TinyGo into its fields, where clang passes a
; pointer to a copy of the whole: the fields are joined again. The
; parameters before and after are left as they are.
%"color.RGBA" = type { i8, i8, i8, i8 }

declare void @DrawCircleV(float, float, float, %"color.RGBA")
declare void @SetShaderValue(i32, ptr captures(none), i32, ptr, i32)

define void @main.dot(float %x, float %y, %"color.RGBA" %c, ptr %v) {
entry:
  call void @DrawCircleV(float %x, float %y, float %x, %"color.RGBA" %c)
  call void @SetShaderValue(i32 3, ptr nonnull %v, i32 1, ptr %v, i32 0)
  ret void
}
