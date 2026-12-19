%struct.Vector2 = type { float, float }
%struct.Seg = type { %struct.Vector2, [2 x i8] }

declare void @DrawSeg(ptr noundef byval(%struct.Seg) align 4, float noundef)
