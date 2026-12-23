// Package drill is what an exercise is made of, apart from how it is
// drawn and heard: what is asked, and what is remembered of the answers.
//
// What is asked:
//   - programs.go has the shapes the ear is to know (intervals, chords,
//     scales, degrees) and the programs, each a row of lessons, that
//     teach them.
//   - rhythm.go has the same for rhythm.
//   - spacing.go picks the next question inside a run of a few minutes.
//
// What is remembered:
//   - cards.go has a card for each thing met, with the day it is due
//     again (FSRS), and the log of every answer given.
//   - mastery.go counts from that log how well each shape is known, and
//     the medal that earns.
//   - progress.go is the rest of what is saved: records, streak, daily
//     goal and settings.
//   - weeklytest.go is the Vekeprøve.
//   - day.go says when the player's day begins. All of these count days,
//     and none may ask Go for the time itself.
package drill
