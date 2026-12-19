%V2 = type { float, float }

declare float @GetFrameTime() #0
declare void @TraceLog(i32 noundef, ptr noundef, ...) #0
declare void @"main.helper"(ptr sret(%V2), ptr byval(%V2))

attributes #0 = { nounwind }
