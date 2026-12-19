; A struct of one field: clang passes and returns the field alone.
%"rl.Id" = type { i32 }

declare i32 @LoadId(ptr)
declare void @UseId(i32, i32)

define void @main.f(ptr %p) {
entry:
  %irfix1 = call ptr @llvm.stacksave.p0()
  %irfix2 = call i32 @LoadId(ptr %p)
  %0 = insertvalue %"rl.Id" poison, i32 %irfix2, 0
  call void @llvm.stackrestore.p0(ptr %irfix1)
  %irfix3 = call ptr @llvm.stacksave.p0()
  %irfix4 = extractvalue %"rl.Id" %0, 0
  call void @UseId(i32 %irfix4, i32 1)
  call void @llvm.stackrestore.p0(ptr %irfix3)
  ret void
}

declare ptr @llvm.stacksave.p0()
declare void @llvm.stackrestore.p0(ptr)