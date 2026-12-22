package look

// busy is what the game last said of itself (SetBusy).
var busy bool

// SetBusy tells the packages that draw whether sound is playing or due.
// The game says it once a frame, when it has taken in the player's
// answer and before it draws: a sound that begins with the answer then
// counts at once.
func SetBusy(b bool) { busy = b }

// Busy tells whether sound is playing or due, so every frame is drawn
// on time. Work that can wait (storing the buttons' pictures) waits
// while it is true.
func Busy() bool { return busy }
