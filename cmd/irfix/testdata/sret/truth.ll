%V2 = type { float, float }
%Font = type { i32, i32, ptr }

declare void @GetMousePosition(ptr dead_on_unwind writable sret(%V2) align 4)
declare void @MeasureTextEx(ptr sret(%V2), ptr byval(%Font), ptr, float, float)
