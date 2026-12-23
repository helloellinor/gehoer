// Tries random.h where it is used, in a JavaScript engine. CI runs it
// before the browser build (.github/workflows/wasm.yml):
//
//	emcc -sEXIT_RUNTIME web/wasm/random_test.c -o random_test.js
//	node random_test.js

#include <stdio.h>
#include <emscripten.h>
#include "random.h"

#define DRAWS (1 << 20)

// intn draws from 0 to n-1 as Go's rand.Intn does: from 31 bits, the
// lowest ones when n is a power of two. (Go draws again for the last few
// numbers of the 31 bits; for so small an n that is next to never.)
static int intn(uint32_t (*draw)(void), int n) {
	return (draw() & 0x7fffffff) % n;
}

// even reports whether every number of every small n comes equally
// often, to within a fiftieth: over six times what chance gives.
static int even(uint32_t (*draw)(void), int tell) {
	int all = 1;
	for (int n = 2; n <= 12; n++) {
		int count[12] = {0};
		for (int i = 0; i < DRAWS; i++) count[intn(draw, n)]++;
		for (int k = 0; k < n; k++) {
			double share = (double)count[k] * n / DRAWS;
			if (share > 0.98 && share < 1.02) continue;
			all = 0;
			if (tell)
				printf("Intn(%d) gives %d %.3f times as "
					"often as it should\n", n, k, share);
		}
	}
	return all;
}

// the draw as it was until 2026-12-22, by way of a float
static uint32_t by_float(void) {
	return (uint32_t)(emscripten_random() * 4294967295.0);
}

int main(void) {
	if (!even(random_bits, 1)) return 1;
	if (even(by_float, 0)) {
		printf("the test does not see the fault it is made for\n");
		return 1;
	}
	printf("random_bits is even\n");
	return 0;
}
