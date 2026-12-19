; Split fields counted all the way down, through named types and
; arrays: a Seg is a Vector2 and two bytes, four fields.
declare void @DrawSeg(ptr byval({ float, float, i8, i8 }), float)

define void @main.f(float %x, i8 %b) {
entry:
  %irfix1 = call ptr @llvm.stacksave.p0()
  %irfix2 = insertvalue { float, float, i8, i8 } poison, float %x, 0
  %irfix3 = insertvalue { float, float, i8, i8 } %irfix2, float 0.000000e+00, 1
  %irfix4 = insertvalue { float, float, i8, i8 } %irfix3, i8 %b, 2
  %irfix5 = insertvalue { float, float, i8, i8 } %irfix4, i8 7, 3
  %irfix6 = alloca { float, float, i8, i8 }
  store { float, float, i8, i8 } %irfix5, ptr %irfix6
  call void @DrawSeg(ptr byval({ float, float, i8, i8 }) %irfix6, float %x)
  call void @llvm.stackrestore.p0(ptr %irfix1)
  ret void
}

declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)