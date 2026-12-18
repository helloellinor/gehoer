package look

// Busy tells whether sound is playing or due, so every frame is drawn
// on time; the game sets it. Work that can wait (storing the buttons'
// pictures) waits while it is true.
var Busy = func() bool { return false }
