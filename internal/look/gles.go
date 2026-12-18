package look

import "runtime"

// GLES tells whether the graphics are OpenGL ES, as on a phone and in a
// browser (WebGL), so the shaders are written for it: else desktop GL.
var GLES = runtime.GOOS == "android" || runtime.GOOS == "js" || TinyWeb
