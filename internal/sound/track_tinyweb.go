//go:build tinyweb

package sound

/*
void gehoer_track_start(int rate);
long long gehoer_track_mixed(void);
int gehoer_clock_zero(int rate, double *since);
int gehoer_track_sample(const short *pcm, int n, int rate);
int gehoer_track_put(int sample, long long at, float gain);
void gehoer_track_cancel(void);
*/
import "C"

import "unsafe"

var calls = trackCalls{
	start: func(rate int) { C.gehoer_track_start(C.int(rate)) },
	mixed: func() int64 { return int64(C.gehoer_track_mixed()) },
	zero: func(rate int) (float64, bool) {
		var since C.double
		ok := C.gehoer_clock_zero(C.int(rate), &since) != 0
		return float64(since), ok
	},
	sample: func(pcm []byte, rate int) int {
		return int(C.gehoer_track_sample(
			(*C.short)(unsafe.Pointer(&pcm[0])),
			C.int(len(pcm)/2), C.int(rate)))
	},
	put: func(sample int, at int64, gain float32) {
		C.gehoer_track_put(C.int(sample), C.longlong(at),
			C.float(gain))
	},
	cancel: func() { C.gehoer_track_cancel() },
}
