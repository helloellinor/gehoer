# Tonestige / honest-staff — context handoff

A record of everything the user has asked for in this work, the current
state, and the open bugs. Written so another model can take over.

## The goal

Teach the difference between a **half step** and a **whole step**, and
relate it to **staff notation**, for a non-musician learner preparing
for the NMH (Noregs Musikkhøgskule) entrance test. The learner is a
visual artist; the *look* matters as much as the logic.

## The pedagogical idea (current direction)

- The learner's real problem: on the staff, a step from a line to the
  next space looks identical whether it is a whole step or a half
  step. It is **invisible which is which**. That is the diabolical
  thing to solve.
- You **cannot** move a staff line closer to a space (fixed geometry),
  so "honest spacing" does not work on a real staff.
- Solution the user wants: draw the staff normally, but make the
  **staff lines and ledger lines that a half step touches stand out**
  — by drawing those lines in a different colour/mood. In treble: the
  E line, the B line, the F line, and the middle-C ledger line each
  have a half step immediately adjacent. A step landing on such a line
  is a half step.
- Earlier detours the user rejected: a solfège (do-re-mi) ladder
  (useful maybe, but not the staff); plain-circle note markers; an
  "honest-spacing" staff.

## Hard requirements the user has stated (all must hold)

1. **Use the existing engraver**, never hand-rolled `rl` primitives
   for notation. Draw with `e.Staff` / `e.StaffLines` / `e.Clef` /
   `e.Head` / `e.Ledgers` / `e.Barline` (engraver/engraver.go). **Read
   the implementation notes in `game/staff.go` (`drawStaff`) and follow
   its conventions** before drawing anything staff-like.
2. **Never plain circles.** Every round marker/dot is a **Sukkerkule**
   (sugar ball): `drawSugarBall` / `drawSugar` (game/sukker.go). (For
   noteheads, use the engraver's note glyphs, not circles at all.)
3. **Use the control layer**, never hand-styled buttons: `pressable`,
   `panel`, `dock`, `row`, and the `mood` type (game/controls.go). Do
   not reach for `drawButton` + `onPanel` + colour constants at call
   sites.
4. **mood is universal** — a button, a note, a staff line, text: any
   drawn thing can carry a mood. Values: `neutral`, `primary` (the
   confirm/forward control, dark), `indicative` (the base yellow
   `colStar`), `right` (green), `wrong` (red), `disabled`. The metaphor
   is a verb's grammatical mood. `moodColour(m) rl.Color` is the
   foreground colour; `renderColour(c)` converts to an engraver colour.
5. **indicative = the base yellow `colStar`.** The lighter/darker
   yellows (`colStarLight` / `colStarDeep`) mean **octave**, not mood —
   never use them for the highlight.
6. **Pre-answer guidance is neutral yellow**; green/red (right/wrong)
   only after the answer is given.
7. **Standard control sizes**: `controlH` (100), `optionH` (72).
   `pressable` defaults corners to `screenCorners` so edge controls
   hug the screen's rounded corners; `dock` rounds its foot to them.
8. **Code in English** (identifiers + comments). Only user-facing
   strings are Nynorsk (e.g. "Halvt steg", "Spel om att").
9. **Discuss names before choosing them** — never pick a name alone.
10. **Previews: open in Preview.app** (`open -a Preview <file>`), not
    Quick Look. Always open previews for the user to see.
11. The app plays every **teacher role** (there is no teacher in the
    room): it establishes the key, points, judges, corrects.

## Open bugs the user has flagged (NOT yet fixed to the user's
## satisfaction)

- **Ledger line is double weight.** The user insists the middle-C
  ledger is drawn at double thickness. `drawHonestStaff` calls
  `e.Ledgers(... false ...)` then `e.Ledgers(... true ...)`; suspect
  this double-draws the single ledger. Likely fix: draw the ledger
  once (the `through=true` pass only for a lone ledger), matching how
  `drawStaff` / `e.Note` do it. Verify against the engraver, do not
  guess.
- **Barline convention.** The user wants a **single barline at the end
  of the measure, not at the start**. `drawStaff` draws barlines at
  BOTH ends (`staffX` and `staffX+width`). The honest-staff mock now
  draws only an end barline. The user also said (ambiguously) it was
  "missing the starting bar line and the ending bar line" — reconcile
  this with `drawStaff` and confirm the intended convention with the
  user.
- **Home/menu headers concatenate titles.** On the lesson/group
  screens the header shows the **category title + the list title**
  concatenated. The user wants **only the list title**. Find where the
  menu header is built (`drawMenuHeader` in game/draw.go, and the title
  logic in the home/program screens) and show the list title alone.

## Current implementation state

- `game/tonestige.go`: a `screenStep` screen. Contains (a) the solfège
  **ladder** + a half/whole-step **question loop** (`stepLayout`,
  `newStepQ`, `answerStep`, `drawStepLadder`), which the user is
  moving away from; and (b) the **honest-staff mock**
  (`drawHonestStaff`, shown via `g.stepHonest` / `PreviewHonest`).
  Reachable as an Intervall-section card "Tonestige" (program id
  `tonestige`, `Program.Step`).
- `game/controls.go`: the control layer (`pressable`, `mood`,
  `moodColour`, `renderColour`, `panel`, `dock`, `row`, `controlH`,
  `optionH`).
- `engraver/engraver.go`: added `StaffLines(buf, x, y, w, func(line
  int) renderer.Color)` — draws each staff line (line 0 = bottom) in
  its own colour, so lines can carry a mood.
- Staff coordinates: `staffPos(diatonic) = diatonic - 30` (E4 bottom
  line = pos 0); `engraver.PosY(y, pos) = y - ss(pos*0.5)`; staff lines
  at even pos 0,2,4,6,8 = E4,G4,B4,D5,F5; the half-step lines are
  E4(0), B4(4), F5(8); middle C = C4 = pos -2 (a ledger below).

## What the honest-staff mock currently draws

A treble staff (engraver), a C-major scale C4..C5 as whole notes, with
the E/B/F staff lines and the middle-C ledger drawn in the `indicative`
yellow, the rest neutral black; a single end barline; caption "gule
liner: eit steg hit er berre halvt". It is a mock, not wired into the
lesson flow.
