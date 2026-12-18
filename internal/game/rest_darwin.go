//go:build darwin && !js && !tinyweb

package game

// glfwPostEmptyEvent is in the GLFW raylib is built with.

/*
void glfwPostEmptyEvent(void);
*/
import "C"

// canRest: the Mac's window may rest when nothing happens (loop.go).
const canRest = true

// wake ends raylib's wait for an event (rl.EnableEventWaiting); GLFW
// lets any thread call it.
func wake() { C.glfwPostEmptyEvent() }
