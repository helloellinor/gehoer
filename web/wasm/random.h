// The game's chance in the browser: everything Go draws (math/rand) is
// made of these bits. Apart from glue.c so random_test.c can try it.

#include <stdint.h>
#include <emscripten/em_math.h>

// random_bits gives 32 bits, each as often 0 as 1. Go takes the lowest
// ones for small numbers: rand.Intn(2) is the last bit alone.
//
// It is the browser's Math.random as a double, which has room for all
// 32. emscripten_random gives the same number as a float, which keeps
// 24: the last eight bits were then nearly always ones, and Intn(2)
// nearly always 1. The browser's crypto would do as well, but a test
// can set Math.random, and so make every run of the game alike.
static uint32_t random_bits(void) {
	return (uint32_t)(emscripten_math_random() * 4294967296.0);
}
