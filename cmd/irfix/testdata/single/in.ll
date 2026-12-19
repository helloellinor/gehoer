; A struct of one field: clang passes and returns the field alone.
%"rl.Id" = type { i32 }

declare %"rl.Id" @LoadId(ptr)
declare void @UseId(%"rl.Id", i32)

define void @main.f(ptr %p) {
entry:
  %0 = call %"rl.Id" @LoadId(ptr %p)
  call void @UseId(%"rl.Id" %0, i32 1)
  ret void
}
