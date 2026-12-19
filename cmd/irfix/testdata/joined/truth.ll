%Vector2 = type { float, float }
%Color = type { i8, i8, i8, i8 }
%Shader = type { i32, ptr }

declare void @DrawCircleV(ptr byval(%Vector2), float, ptr byval(%Color))
declare void @SetShaderValue(ptr byval(%Shader), i32 noundef, ptr, i32)
