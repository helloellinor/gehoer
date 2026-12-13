package game

// Measures that stand to one another as musical intervals do, in
// equal temperament: n half steps is 2^(n/12) (Sak 196).
const (
	fourth     = 1.3348398541700344 // 2^(5/12), kvart
	tritone    = 1.4142135623730951 // 2^(6/12) = √2, tritonus
	fifth      = 1.4983070768766815 // 2^(7/12), kvint
	minorSixth = 1.5874010519681994 // 2^(8/12), liten sekst
	majorTenth = 2.5198420997897464 // 2^(16/12), stor ters + oktav

	semitone     = 1.0594630943592953 // 2^(1/12), halvtone
	wholeTone    = 1.1224620483093730 // 2^(2/12), heiltone
	minorThird   = 1.1892071150027210 // 2^(3/12), liten ters
	majorNinth   = 2.2449241966187460 // 2^(14/12), stor none
	majorThird   = 1.2599210498948732 // 2^(4/12), stor ters
	majorSeventh = 1.8877486253633868 // 2^(11/12), stor septim
	minorNinth   = 2.1189620100417091 // 2^(13/12), liten none
)

// golden is the golden ratio φ, (1+√5)/2: no interval, the old
// proportion of art (the piano's keys, piano3d.go).
const golden = 1.6180339887498949
