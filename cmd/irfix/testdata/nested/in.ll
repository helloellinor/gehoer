; Split fields counted all the way down, through named types and
; arrays: a Seg is a Vector2 and two bytes, four fields.
declare void @DrawSeg(float, float, i8, i8, float)

define void @main.f(float %x, i8 %b) {
entry:
  call void @DrawSeg(float %x, float 0.000000e+00, i8 %b, i8 7, float %x)
  ret void
}
