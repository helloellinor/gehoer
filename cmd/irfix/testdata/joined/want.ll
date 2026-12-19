; A small struct split by TinyGo into its fields, where clang passes a
; pointer to a copy of the whole: the fields are joined again. The
; parameters before and after are left as they are.
%"color.RGBA" = type { i8, i8, i8, i8 }

declare void @DrawCircleV(ptr byval({ float, float }), float, ptr byval(%"color.RGBA"))
declare void @SetShaderValue(ptr byval({ i32, ptr }), i32, ptr, i32)

define void @main.dot(float %x, float %y, %"color.RGBA" %c, ptr %v) {
entry:
  %irfix1 = call ptr @llvm.stacksave.p0()
  %irfix2 = insertvalue { float, float } poison, float %x, 0
  %irfix3 = insertvalue { float, float } %irfix2, float %y, 1
  %irfix4 = alloca { float, float }
  store { float, float } %irfix3, ptr %irfix4
  %irfix5 = alloca %"color.RGBA"
  store %"color.RGBA" %c, ptr %irfix5
  call void @DrawCircleV(ptr byval({ float, float }) %irfix4, float %x, ptr byval(%"color.RGBA") %irfix5)
  call void @llvm.stackrestore.p0(ptr %irfix1)
  %irfix6 = call ptr @llvm.stacksave.p0()
  %irfix7 = insertvalue { i32, ptr } poison, i32 3, 0
  %irfix8 = insertvalue { i32, ptr } %irfix7, ptr %v, 1
  %irfix9 = alloca { i32, ptr }
  store { i32, ptr } %irfix8, ptr %irfix9
  call void @SetShaderValue(ptr byval({ i32, ptr }) %irfix9, i32 1, ptr %v, i32 0)
  call void @llvm.stackrestore.p0(ptr %irfix6)
  ret void
}

declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)