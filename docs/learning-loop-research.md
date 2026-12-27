# The learning loop: what brings players back, and what makes them learn

Research notes on Gehør's habit and reward loop, December 2026. The
goal: as many players as possible coming back, and as much learning as
possible for them, with learning weighed slightly above coming back.

How to read this document:

- Section 1 describes the loop as the code has it.
- Section 2 is **findings**. Each one names its source with a link, and
  says nothing the source does not say. Where only an abstract or a
  summary was read, the finding says so.
- Section 3 is **recommendations**: our own conclusions for Gehør, not
  research results. Each names the findings it rests on (L1, L2 …).
- Section 4 lists what the user has decided and what is still open.

`docs/pedagogy-research.md` covers what the admission tests ask and how
people learn to hear; its findings are cited here as P-F1, P-F2 …
The two documents agree; where they touch, this one says so.

## 1. The loop as it stands

Per answer: the tones, the answer, a word and sparks, the name said and
the tones again. A wrong answer plays the difference («Høyr
skilnaden»). Points are (10 + speed) × combo; now and then luck
multiplies them (`internal/praise/luck.go`).

Per session: a lesson (fixed length, passed at 80 %), gjentaking (at
most 15 cards that FSRS says are due), or Spel: three lives, a clock
on each question, a new level when six balls are filled (a right answer
fills one, one in under 1.7 seconds two), a record to beat. Every Spel
run starts at level 1.

Per day: the streak is kept by one right answer; the daily goal is 20
right answers and starts at 3. A freeze is earned every 7 days, at most
2 held (`internal/game/habit.go`, `internal/drill/progress.go`).

Over time: a rank from all points ever won; a medal per interval,
bronze to gold, from the share right of its last answers, never lost;
statistics of what is mixed up.

Inside a Spel run the next interval is chosen by ARTS (Mettler &
Kellman), the clock is tuned to keep the player at 78–90 % right, and
between days FSRS schedules the cards (`internal/drill`).

## 2. Findings

### Learning

**L1. Practice mixed with plain listening.** Over four days, with the
same number of sounds each day, a regimen of continuous practice on
musical-interval comparison gave no measurable learning; practice
alternated with periods of only hearing the intervals, no judgement
asked, gave clear improvement, which carried over to an untrained
stimulus and an untrained interval-identification task. Two control
groups, given only the practice or only the listening of that regimen,
did not learn. Musical background predicted the starting level, not the
amount learned
([Little, Cheng & Wright 2019](https://pmc.ncbi.nlm.nih.gov/articles/PMC6384134);
abstract read, the full text was not reachable). Also P-F15.

**L2. The same effect elsewhere.** In frequency discrimination the
extra listening helped whether it came before, between or after
practice, and even during an unrelated written task, as long as it used
the practised frequency
([Wright et al. 2010](https://experts.arizona.edu/en/publications/enhancing-perceptual-learning-by-combining-practice-with-periods-/);
abstract and press release). In speech (a new phonetic category; a
foreign accent), practice and listening each gave little alone, and
alternating them gave as much or more than practising throughout;
«practice appears to serve as a catalyst»
([Wright, Baese-Berk, Marrone & Bradlow 2015](https://pmc.ncbi.nlm.nih.gov/articles/PMC4545053);
abstract). In vision, small doses of two tasks on the same stimulus,
too small to work alone, beat the same total practice on one task
([Szpiro, Wright & Carrasco 2014](https://pmc.ncbi.nlm.nih.gov/articles/PMC4651013);
abstract). Limits: most of the human auditory evidence comes from one
laboratory, and listening alone, without practice that day, gives no
learning in adults.

**L3. Possible mechanism.** Doing a task and succeeding at it releases
learning signals that also strengthen what is seen or heard at the
time, even if it is not part of the task
([Seitz & Watanabe 2005](https://homepages.inf.ed.ac.uk/pseries/CCN/SeitzWatanabe2005.pdf)).
Listeners learned the structure of an unfamiliar musical scale from
25–30 minutes of passive listening
([Loui, Wessel & Hudson Kam 2010](https://pmc.ncbi.nlm.nih.gov/articles/PMC2927013);
abstract).

**L4. A daily minimum.** On two auditory discrimination tasks, learning
carried over between days only above a certain number of trials per
day, and more trials beyond that added nothing; the number differed
between the tasks
([Wright & Sabin 2007](https://link.springer.com/doi/10.1007/s00221-007-0898-z);
[review](https://pmc.ncbi.nlm.nih.gov/articles/PMC4545053)). Nobody has
measured it for naming intervals.

**L5. Interleaving and spacing.** Mixed practice beat blocked practice
for naming melodic intervals when no reference songs or singing were
used; most learners wrongly believed blocking worked better
([Wong, Chen & Lim 2021](https://ink.library.smu.edu.sg/soss_research/4316)).
Spacing helped interval naming, more for larger intervals
([Hua 2015](https://digitalcommons.memphis.edu/etd/1262)). Also P-F15.

**L6. Difficulty.** For two-choice learning tasks, about 85 % right
gives the fastest learning
([Wilson, Shenhav, Straccia & Cohen 2019](https://pmc.ncbi.nlm.nih.gov/articles/PMC6831579)).
The proof is for two choices; Spel has up to twelve.

**L7. Rewards and motivation.** In a meta-analysis of 128 experiments,
tangible rewards given for doing, completing or doing well at a task
lowered intrinsic motivation; positive feedback did not
([Deci, Koestner & Ryan 1999](https://pubmed.ncbi.nlm.nih.gov/10589297/)).
Gamification of learning has small to medium effects: g = .49 on
cognitive and .36 on motivational outcomes; social interaction, and
competition combined with collaboration, strengthened behavioural
outcomes
([Sailer & Homner 2020](https://link.springer.com/article/10.1007/s10648-019-09498-w)).

### Coming back

**L8. Streaks.** Duolingo's A/B tests: separating the streak from the
daily goal raised day-14 retention by 3.3 % and the share of new
learners on a streak by 19 %; learners who reach a 7-day streak are 2.4
times as likely to come back the next day
([Duolingo](https://blog.duolingo.com/improving-the-streak)); holding
up to two freezes raised daily active learners slightly
([Duolingo](https://blog.duolingo.com/duolingo-streak-research/)).

**L9. Broken streaks.** In seven studies, an intact streak raised later
engagement compared with a broken one, even when the behaviour behind
both was the same. The effect was stronger when people blamed
themselves for the break and weaker when the streak could be repaired;
people often gave up the activity after a break
([Silverman & Barasch 2023](https://udspace.udel.edu/items/42ce576b-8e1f-429a-8541-e29e48dbcfbb)).

**L10. Habit.** Automaticity took a median of 66 days (18 to 254) for a
daily behaviour tied to a cue; one missed day did not matter, many did;
the cue must be steady, clock time need not be
([Lally et al. 2010, UCL summary](https://www.ucl.ac.uk/news/2009/aug/how-long-does-it-take-form-habit)).

**L11. Notifications.** Duolingo treats the choice of a reminder's text
as a bandit problem: a text sent recently loses value and recovers with
time; the reward is a lesson within two hours
([Yancey & Settles 2020](https://research.duolingo.com/papers/yancey.kdd20.pdf)).

**L12. Casual games and other ear trainers.** Commentary on Block Blast
credits short runs, instant restart and losses that feel like one's own
mistake; published retention figures conflict (day 30 from 7 % to
21 %) and come from vendors and blogs
([example](https://maf.ad/en/blog/block-blast/)). Reviews of ear
trainers: Complete Ear Trainer is praised as habit-forming and blamed
for a fixed order that does not adapt and moves too fast; ToneGym is
seen as the gamified, streak-based choice with basic exercises;
Functional Ear Trainer (scale degrees after a cadence) rates highest
([comparison](https://fifths.io/blog/best-ear-training-apps/),
[App Store](https://apps.apple.com/us/app/complete-ear-trainer/id1012455471)).
These are reviews and opinion, not research.

## 3. Recommendations for Gehør (ours)

What Gehør already does that the findings support: the streak apart
from the daily goal, two freezes (L8); the head start on the goal; the
clock tuned to about 85 % (L6); mixing intervals and spacing them (L5);
playing the difference after a mistake; medals and «Endeleg!» as
feedback on competence (L7).

1. **Spel grades the cards** (L5). Only gjentaking graded FSRS cards,
   so a player who only played Spel saw the pile of due cards grow
   while practising daily. *Done in this PR*: the first answer of a day
   to a card, in any mode, is its review.
2. **Learning before luck** (L7). Luck came on one right answer in
   five and took the place of «Endeleg!» and the better grade. *Done
   in this PR*: those come first, and luck comes on one in twenty.
3. **The reminder at the player's time** (L10, L11). It rang when the
   soonest card fell due, at any hour, always with the same words.
   *Done in this PR*: at the time of day play began, 08:00–21:00, not
   on a day already played, with words that change by the day.
4. **Listening in the pauses** (L1–L3; P-F15 says the same). Play the
   run's intervals, mostly the missed ones, with their names, while the
   end board shows, cut off by any tap. Build it as an experiment that
   can be switched off, and measure it with 7.
5. **Spel nearer the player's level.** Every run started at level 1,
   where a returning player is far above 85 % (L6). *Done*: a run still
   starts at level 1, but the levels more than three below the best
   pass after one right answer, quietly (`headStartLevels` in
   `internal/run/blitz.go`). Everyone climbs the same ladder, so the
   records stay comparable.
6. **Repair a broken streak** (L9). *Done*: freezes are gone. On the
   day of coming back, after at most three missed days, the goal for
   today and for each missed day repairs the streak; a teacher can
   repair a pupil's streak from the teacher's page («Bøt rekkja»).
   Still open: not showing a large 0 after a break.
7. **A fair weekly check.** Everything the game measures now moves with
   the player's level, so it cannot show learning. A short weekly test,
   the same mix each week, no clock, feedback at the end. Per P-F2,
   multiple-choice answers overstate ear skill, so let the player play
   the answer on the piano or type it. It also gives the teacher page a
   real progress line.
8. **The daily goal** (L4): count answers or effort, not right answers,
   which reward the easiest lesson; whether 20 is enough can be read
   from the answer logs.
9. **Classes** (L7): a shared goal for a teacher's class, rather than
   leagues that reward points.

## 4. Decisions

Made by the user (2026-12-18):

- Research may overrule earlier decisions made by feel, as long as each
  change is documented and can be rolled back after playtesting.
- Build 1, 2 and 3 above (this PR). Each is its own commit with a
  switch or the old values in a comment.
- Not now: 4. The user's point: a listening section of its own would
  not be sought out, so listening has to come without being chosen. It
  stays a proposal. «Høyr skilnaden» stays as it is.

- Build 5 as a fast warm-up, three levels below the best (2026-12-18,
  after PR #21).
- Streaks: a repair is welcome, a freeze is not. A teacher may repair a
  pupil's streak, and players outside a class need a way of their own.
  Note against it: in Duolingo's tests, holding up to two freezes
  raised daily active learners slightly (L8); repair is what weakens
  the harm of a break (L9).
- How a repair works: catching up within three missed days (20 right
  answers for each), or the teacher; freezes already held vanish. The
  word is «bøta» (Old Norse bœta, to make good).

- Build 7 as «Vekeprøve», inside gjentaking (2026-12-18): once a week
  the first gjentaking opens with it. Exam-like: every known interval
  once, upward, all known intervals to choose from; no colour, word,
  points or goal until the end; a question sounds at most three times.
  The board shows the score beside last week's, then goes on to the
  due cards. Saved as `weeklyTests` in framgang.json, logged with source
  `weeklyTest`. A right answer grades its card as practice does (the
  day's first only); a wrong one makes it due again at once, even if
  graded earlier that day. «Sjå svara» lists every answer, and a tap
  plays it again. Differs from 7 as written: the mix grows with what is
  known, so scores of different weeks are only comparable while the
  known intervals stay the same; answers are chosen, not played (P-F2
  says that overstates skill); the teacher page does not show it yet.
  To take it out: `weeklyTestDue` in internal/game/weeklytest.go
  returns false.

Open: 8 and 9.
