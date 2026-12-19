%struct.Color = type { i8, i8, i8, i8 }
%struct.Rect = type { float, float, float, float }

declare void @ClearBackground(ptr noundef byval(%struct.Color) align 1) #0
declare void @DrawRectangleRec(ptr byval(%struct.Rect), ptr byval(%struct.Color))

attributes #0 = { nounwind }
