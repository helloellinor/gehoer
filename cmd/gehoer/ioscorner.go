//go:build (js || tinyweb) && touch

package main

// iosCorner is the corner radius, in points, of the iPhone or iPad with a
// screen of w × h points (upright); 0 for the square-cornered ones.
func iosCorner(w, h float64, ipad bool) float64 {
	if ipad {
		// the iPads without a home button have round corners, all alike
		switch {
		case w == 768 && h == 1024, w == 810 && h == 1080, w == 834 && h == 1112:
			return 0 // with a home button
		}
		return 18
	}
	switch [2]float64{w, h} {
	case [2]float64{375, 812}: // X, XS, 11 Pro
		return 39
	case [2]float64{414, 896}: // XR, 11 (XS Max and 11 Pro Max are 39)
		return 41.5
	case [2]float64{360, 780}: // 12 mini, 13 mini
		return 44
	case [2]float64{390, 844}: // 12, 12 Pro, 13, 13 Pro, 14, 16e
		return 47.33
	case [2]float64{428, 926}: // 12 Pro Max, 13 Pro Max, 14 Plus
		return 53.33
	case [2]float64{393, 852}, [2]float64{430, 932}: // 14 Pro to 16, Max and Plus
		return 55
	case [2]float64{402, 874}, [2]float64{440, 956}: // 16 Pro, 16 Pro Max
		return 62
	}
	return 0 // the ones with a home button: square corners
}
