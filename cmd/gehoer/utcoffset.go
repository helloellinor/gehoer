//go:build darwin || android

package main

// The player's clock on the Mac and on Android (game.Platform,
// UTCOffset), asked of the system's own C library. Go's time.Local will
// not do: on Android it is UTC, and on the Mac it is the zone the game
// was started in.

/*
#include <time.h>

// utcOffset gives how many seconds the clock is ahead of UTC at the
// moment t. tzset reads the zone anew, so a journey or a change in the
// settings counts at once; localtime_r alone need not.
static long utcOffset(long long t) {
	time_t at = (time_t)t;
	struct tm tm;
	tzset();
	return localtime_r(&at, &tm) ? tm.tm_gmtoff : 0;
}
*/
import "C"

import "time"

func utcOffset(t time.Time) int {
	return int(C.utcOffset(C.longlong(t.Unix())))
}
