# The research behind Gehør

A compendium of every source the game rests on, for selling Gehør to
music schools (kulturskoler, upper secondary schools with the music,
dance and drama programme, folk high schools, conservatory prep). The
pitch deck (`deck.html`) and the homepage (`index.html`) in this folder
cite only what is written here, by the numbers used here. Both are
in bokmål, the written standard most schools in the audience use, and
their screenshots show the game's bokmål texts (where the review mode
is called «Gjentagelse»).

Each source has: the full reference, what it found in plain words, what
Gehør does with it (with the file in the code), and how strong the
evidence is. References were checked against the publisher's record,
a library catalogue or the authors' own pages on 2026-12-18, and every
DOI was looked up in Crossref and resolves to the title given.

Two research documents on main go deeper, and this one cites their
findings by number:

- `docs/pedagogy-research.md` (PR #20): the admission tests in Norway
  and abroad, and how people learn to hear. Findings **F1–F17**,
  recommendations in its section 3.
- `docs/learning-loop-research.md` (PR #21): habit, retention, rewards
  and spaced repetition in the game. Findings **L1–L12**.

The rhythm plan (`rytme-plan.md`, not in this repository) gave the
Norwegian rhythm sources in section 7; F9 summarises it.

Where a source here is also a finding there:

- F1: 34, 35, 41 (the national test). F2: 40. F3–F5: 41.
- F7: 43. F9: 36, 47–50. F10: 45. F11: 46.
- F15 and L5: 10, 13, 39. F15 and L1: 37. L2: 38.
- L6: 18. L7: 51, 54. L8: 55. L9: 53. L10: 52.

## What Gehør has, and what is not there yet

The pitch claims only what is on `origin/main` on 2026-12-18 (after
PR #21). Checked in the code:

- On main: FSRS scheduling, fed by practice in every mode (the first
  answer of a day to a card is its review; «Gjentaking» asks the due
  cards); ARTS ordering inside a «Spel» run; the difficulty tuner
  (78–90 % right); mixing, with what the player confuses asked more
  often in a run; «Høyr skilnaden» after a wrong answer; words about
  learning («Endeleg!», a better grade) said before any luck word, and
  luck on one right answer in twenty; on Android, a reminder at the
  time of day the player usually plays (08–21), not on a day already
  played; a listen-only mode for every lesson (shapes played and
  named, no question); rhythm by ear and by notes, with syllables, one
  and two hands; intervals, chords with inversions, scales and modes,
  major or minor, scale degrees, the circle of fifths, key signatures,
  G and F clef; the statistics screen; the teacher page with classes,
  class codes and each pupil's progress; nynorsk, bokmål and English;
  no ads, no third-party scripts.
- Depends on a service outside this repository: what each pupil mixes
  up, on the teacher page, comes from Gehørsanalyse (`-analyse` on the
  server). Do not claim it until that service runs for schools.
- Not on main, and not decided: listening placed automatically between
  rounds (the user said not now; L-recommendation 4); a weekly fair
  learning check (L-recommendation 7); the test tasks Gehør lacks
  (melody correction, rhythm dictation, finding the tonic, metre by ear
  and by score, figured bass and analysis, a mock exam;
  `docs/opptaksprove-nmh.md`, F-recommendations 1–8). The pitch lists
  the test tasks as «manglar enno» and leaves the rest out.

## How strong is the evidence

- **Strong**: a meta-analysis or a large review, and many replications.
- **Good**: peer-reviewed experiments, replicated at least in part.
- **Theory**: a model, a simulation, or a long teaching tradition. It
  shapes the design; it does not by itself prove that pupils learn more.
- **Context**: facts about the Norwegian schools and tests, from the
  institutions themselves or from studies of them.
- **Design only**: research from outside learning (consumer behaviour,
  gambling). It explains a design choice. It is not a selling point,
  and the pitch leaves it out.

## What we do not claim

Gehør itself has not been tested in a controlled study. Everything here
says that the methods it uses work in other studies, with other
material. The honest pitch is: «built on the methods with the best
evidence, and we want to measure it with you». A pilot with a school,
measured before and after, is the natural next step.

---

## 1. Spaced repetition: practice spread out over days

**In plain words.** We forget fast at first and then more slowly. If
you practise something again just as you are about to forget it, the
memory lasts longer each time. The same total practice time, spread
over many days, gives far better long-term memory than one long
session. This is called the spacing effect, and it is one of the oldest
and best-replicated findings in psychology.

**In Gehør.** Every interval, chord, scale, key and scale degree a pupil
has met becomes a card. A scheduler (FSRS) works out, for each card and
each pupil, the day the chance of still knowing it falls to 90 %. The
first answer of a day to a card, in any mode, is its review; the rest
of that day is extra practice and leaves the schedule alone. The
«Gjentaking» (review) mode asks the cards that are due today. A wrong
answer brings the card back soon; a slow or replayed answer counts as
«hard». (`internal/drill/cards.go`, `internal/game/answer.go`; L5,
L-recommendation 1)

**Sources**

1. Ebbinghaus, H. (1885). *Über das Gedächtnis: Untersuchungen zur
   experimentellen Psychologie.* Leipzig: Duncker & Humblot. English:
   *Memory: A Contribution to Experimental Psychology* (H. A. Ruger &
   C. E. Bussenius, Trans., 1913). New York: Teachers College, Columbia
   University. The forgetting curve, and the first evidence that spread
   practice saves relearning. **Strong** (replicated many times since).

2. Cepeda, N. J., Pashler, H., Vul, E., Wixted, J. T., & Rohrer, D.
   (2006). Distributed practice in verbal recall tasks: A review and
   quantitative synthesis. *Psychological Bulletin, 132*(3), 354–380.
   https://doi.org/10.1037/0033-2909.132.3.354
   A meta-analysis of 839 assessments from 317 experiments: spaced
   practice beats massed practice, and the best gap grows with how long
   you want to remember. **Strong.**

3. Dunlosky, J., Rawson, K. A., Marsh, E. J., Nathan, M. J., &
   Willingham, D. T. (2013). Improving students' learning with effective
   learning techniques: Promising directions from cognitive and
   educational psychology. *Psychological Science in the Public
   Interest, 14*(1), 4–58. https://doi.org/10.1177/1529100612453266
   Reviewed ten common study techniques. Only two were rated «high
   utility»: distributed practice and practice testing. Gehør is built
   on exactly those two. **Strong.**

4. Ye, J., Su, J., & Cao, Y. (2022). A stochastic shortest path
   algorithm for optimizing spaced repetition scheduling. In
   *Proceedings of the 28th ACM SIGKDD Conference on Knowledge Discovery
   and Data Mining* (pp. 4381–4390). ACM.
   https://doi.org/10.1145/3534678.3539081
   The paper behind FSRS: a memory model fitted to the logs of a large
   language-learning app, and a schedule computed from it. **Good**
   (engineering, measured on real learners' data).

5. Su, J., Ye, J., Nie, L., Cao, Y., & Chen, Y. (2023). Optimizing
   spaced repetition schedule by capturing the dynamics of memory.
   *IEEE Transactions on Knowledge and Data Engineering, 35*(10),
   10085–10097. https://doi.org/10.1109/TKDE.2023.3251721
   The extended version of the model. **Good.**

6. Open Spaced Repetition. *FSRS* (Free Spaced Repetition Scheduler)
   and *srs-benchmark*. https://github.com/open-spaced-repetition
   The open-source scheduler Gehør uses (the Go library `go-fsrs` v4,
   FSRS-6 default parameters, 90 % target retention), and the public
   benchmark comparing it with older schedulers on flashcard reviews.
   FSRS is also the scheduler in Anki, the most widely used flashcard
   program. **Good** (open data, open code).

39. Hua, H. Y.-C. (2015). *Effects of spaced practice on learning
    musical intervals* (Thesis). University of Memphis.
    https://digitalcommons.memphis.edu/etd/1262
    187 people learned six intervals with narrow, medium or wide
    spacing; spacing helped more the larger the interval. **Good**
    (one unpublished study, directly about intervals).

## 2. Retrieval practice: answering, rather than reading again

**In plain words.** Pulling an answer out of your memory strengthens it
more than looking at it again. A test is a learning event, not only a
measurement. This is the testing effect. In ear training it means:
hear, answer, get told at once, again and again.

**In Gehør.** Everything is a question. The pupil hears and answers
before the answer is shown; a wrong answer is followed by «Høyr
skilnaden» (hear the difference): the right and the chosen interval
played one after the other. (`internal/game/answer.go`,
`internal/game/playback.go`, `internal/game/draw.go`)

**Sources**

7. Roediger, H. L., III, & Karpicke, J. D. (2006). Test-enhanced
   learning: Taking memory tests improves long-term retention.
   *Psychological Science, 17*(3), 249–255.
   https://doi.org/10.1111/j.1467-9280.2006.01693.x
   Students who were tested remembered more after a week than students
   who re-read the same text, even though re-reading felt better at the
   time. **Strong** (part of a very large body of replications).

8. Dunlosky et al. (2013), above: practice testing rated «high
   utility». **Strong.**

9. Hattie, J., & Timperley, H. (2007). The power of feedback. *Review
   of Educational Research, 77*(1), 81–112.
   https://doi.org/10.3102/003465430298487
   Feedback about the task, given close to the attempt, is among the
   strongest influences on learning. **Strong** (review).

## 3. Interleaving: mixing what is practised

**In plain words.** Practising one thing at a time (ten fifths, then
ten fourths) feels easier, and pupils believe it works better. Mixing
them makes the ear compare, and it teaches the difference between them.
Tested on musical intervals directly: mixed practice gave better
interval identification.

**In Gehør.** Once a lesson has introduced a few intervals, they come
mixed. The «Spel» game and «Gjentaking» mix everything the pupil has
met. Inside a «Spel» run, the intervals the player mixes up are asked
more often; the statistics screen shows which pairs get confused.
(`internal/game/habit.go` `pickWeighted`, `internal/drill/cards.go`
`confusion`)

**Sources**

10. Wong, S. S. H., Chen, S., & Lim, S. W. H. (2021). Learning melodic
    musical intervals: To block or to interleave? *Psychology of Music,
    49*(4), 1027–1046. https://doi.org/10.1177/0305735620922595
    Novices learned melodic intervals blocked or interleaved. Without
    reference songs, interleaving gave clearly better identification;
    most learners still believed blocking had worked better. **Good**
    (directly about intervals).

11. Kornell, N., & Bjork, R. A. (2008). Learning concepts and
    categories: Is spacing the «enemy of induction»? *Psychological
    Science, 19*(6), 585–592.
    https://doi.org/10.1111/j.1467-9280.2008.02127.x
    Learning painters' styles: interleaved examples beat blocked ones,
    and most learners judged the opposite. **Good.**

12. Carter, C. E., & Grahn, J. A. (2016). Optimizing music learning:
    Exploring how blocked and interleaved practice schedules affect
    advanced performance. *Frontiers in Psychology, 7*, 1251.
    https://doi.org/10.3389/fpsyg.2016.01251
    Advanced clarinettists: interleaved practice gave better performance
    ratings than blocked. Small sample. **Good** (music, small).

13. Pavlik, P. I., Jr., Hua, H., Williams, J., & Bidelman, G. M. (2013).
    Modeling and optimizing forgetting and spacing effects during
    musical interval training. In *Proceedings of the 6th International
    Conference on Educational Data Mining.* Memphis, TN.
    https://digitalcommons.memphis.edu/facpubs/8219
    Forgetting and spacing measured in interval training itself. **Good**
    (only the abstract was checked).

## 4. Perceptual learning and response time

**In plain words.** Hearing intervals is a perceptual skill, like a
radiologist reading X-rays: it is learned from many short examples
with feedback, until the answer comes without thinking. How fast a
right answer comes tells how well it is learned. A slow right answer
needs more practice than a fast one.

**In Gehør.** Inside a «Spel» run, the next question is chosen by ARTS
(adaptive response-time-based sequencing): a missed interval returns
after two other questions (never at once, so the answer is not still in
working memory), a slow right answer returns soon, a quick one later.
The constants are the published ones. (`internal/drill/spacing.go`)

**Sources**

14. Kellman, P. J., & Massey, C. M. (2013). Perceptual learning,
    cognition, and expertise. In B. H. Ross (Ed.), *The Psychology of
    Learning and Motivation* (Vol. 58, pp. 117–165). Academic Press.
    https://doi.org/10.1016/B978-0-12-407237-4.00004-9
    Review of perceptual learning in education. **Good** (review).

15. Mettler, E., Massey, C. M., & Kellman, P. J. (2011). Improving
    adaptive learning technology through the use of response times. In
    L. Carlson, C. Hölscher, & T. Shipley (Eds.), *Proceedings of the
    33rd Annual Conference of the Cognitive Science Society* (pp.
    2532–2537). Cognitive Science Society.
    https://kellmanlab.psych.ucla.edu/files/mettler_massey_kellman_2011.pdf
    Introduces ARTS. **Good.**

16. Mettler, E., & Kellman, P. J. (2014). Adaptive response-time-based
    category sequencing in perceptual learning. *Vision Research, 99*,
    111–123. https://doi.org/10.1016/j.visres.2013.12.009
    ARTS applied to learning perceptual categories; the constants Gehør
    uses are from its Table 1. **Good.**

17. Mettler, E., Massey, C. M., & Kellman, P. J. (2016). A comparison
    of adaptive and fixed schedules of practice. *Journal of
    Experimental Psychology: General, 145*(7), 897–917.
    https://doi.org/10.1037/xge0000170
    Adaptive scheduling by accuracy and response time beat a
    well-chosen fixed schedule. **Good.**

## 5. Listening without a question, between practice

**In plain words.** In lab studies of pitch and interval learning,
practice mixed with short spells of plain listening to the same sounds
gave more learning than practice alone, for the same time spent.
Listening alone taught nothing; it worked only next to practice.

**In Gehør.** Every lesson can be opened to listen only: its intervals
or chords are played and named, with no question («Lytt»,
`internal/game/lesson.go` `startListen`). Placing such listening
automatically between rounds was proposed (L-recommendation 4); the
user decided not now, so the pitch does not promise it.

**Sources**

37. Little, D. F., Cheng, H. H., & Wright, B. A. (2019). Inducing
    musical-interval learning by combining task practice with periods
    of stimulus exposure alone. *Attention, Perception, &
    Psychophysics, 81*, 344–357.
    https://doi.org/10.3758/s13414-018-1584-x
    Four days of interval comparison. Continuous practice gave no
    measurable learning in those four days; practice alternated with
    listening did, and it carried over to an untrained naming task.
    **Good**, with limits: one lab, a four-day study, comparison
    rather than naming as the trained task. Do not say «drill teaches
    nothing».

38. Wright, B. A., Sabin, A. T., Zhang, Y., Marrone, N., & Fitzgerald,
    M. B. (2010). Enhancing perceptual learning by combining practice
    with periods of additional sensory stimulation. *Journal of
    Neuroscience, 30*(38), 12868–12877.
    https://doi.org/10.1523/JNEUROSCI.0487-10.2010
    The extra listening helped before, between or after practice.
    **Good** (same lab as 37).

## 6. The right difficulty: about 85 % right

**In plain words.** If everything is right, nothing is learned; if most
is wrong, the pupil gives up. A mathematical model of learning shows
the fastest learning near 85 % right.

**In Gehør.** In the «Spel» game the clock adjusts itself: above 90 %
right over the last 16 answers the clock runs faster, below 78 % it
gives more time. (`internal/game/habit.go` `tune`)

**Source**

18. Wilson, R. C., Shenhav, A., Straccia, M., & Cohen, J. D. (2019).
    The Eighty Five Percent Rule for optimal learning. *Nature
    Communications, 10*, 4646.
    https://doi.org/10.1038/s41467-019-12552-4
    **Theory**: proved for a class of learning algorithms on two-choice
    tasks, and shown in simulations and models of animal learning; not
    tested on pupils. «Spel» has up to twelve choices, so 85 % is a
    sensible target there, not a proven optimum. Say so when citing it.

## 7. Sound before symbol, and syllables for rhythm

**In plain words.** Children learn to speak before they read. Music
pedagogy in the traditions of Kodály and Gordon asks the same order:
hear and play a pattern first, give it a name, and only then read it.
For rhythm, spoken syllables (ta, ta-ka) help pupils read rhythm better
than counting does.

**In Gehør.** The rhythm programme goes: hear and tap, then say the
syllables, then read with syllables, then read alone. The order of the
content (beat, halves, triple meter, divisions, long notes, rests, ties)
follows Gordon's rhythm content sequence. The half step and whole step
are taught on a tone ladder by ear before the staff. Scale degrees are
heard against a cadence (I–IV–V–I), so each tone is heard by its
function in the key; they are named by numbers, and Gehør uses no
solfège (`do re mi`), which is little used in Norway.
(`internal/drill/rhythm.go`, `internal/game/wholehalfsteps.go`,
`internal/game/scaledegrees.go`)

**Sources**

19. Gordon, E. E. (2012). *Learning Sequences in Music: A Contemporary
    Music Learning Theory* (2012 ed.). Chicago: GIA Publications.
    Skill learning sequence (aural/oral, verbal association, symbolic
    association) and the rhythm content sequence. **Theory.**

20. Choksy, L. (1999). *The Kodály Method I: Comprehensive Music
    Education* (3rd ed.). Upper Saddle River, NJ: Prentice Hall.
    Sound before symbol in Kodály practice. Gehør takes the order, and
    leaves out the solfège. **Theory** (teaching tradition).

21. Bebeau, M. J. (1982). Effects of traditional and simplified methods
    of rhythm-reading instruction. *Journal of Research in Music
    Education, 30*(2), 107–119. https://doi.org/10.2307/3345042
    First graders taught with speech cues (syllables) read rhythm better
    than those taught with counting. **Good** (small samples).

22. Colley, B. (1987). A comparison of syllabic methods for improving
    rhythm literacy. *Journal of Research in Music Education, 35*(4),
    221–235. https://doi.org/10.2307/3345075
    160 pupils in grades 2–3: a syllable system that tells duple from
    triple subdivision gave the larger gains. **Good.**

45. Bigand, E., & Poulin-Charronnat, B. (2006). Are we «experienced
    listeners»? A review of the musical capacities that do not depend
    on formal musical training. *Cognition, 100*(1), 100–130.
    https://doi.org/10.1016/j.cognition.2005.11.007
    Untrained listeners already hear much of the tonal hierarchy and
    harmonic tension; what they lack is the names. For an adult
    beginner, much of ear training is attaching names to what the ear
    already tells apart. **Good** (review).

46. Nichols, B. E., & Springer, D. G. (2025). Piano history, aural
    skills, and working memory predict melodic dictation performance.
    *Frontiers in Psychology, 16*, 1579714.
    https://doi.org/10.3389/fpsyg.2025.1579714
    34 music students: tonal working memory, years of piano and
    semesters of ear training predicted dictation. **Good**, but
    correlational: it supports a keyboard in ear training, it does not
    show that Gehør's piano causes better dictation. (Author initials
    from PR #20; check before printing.)

### Rhythm: Norwegian practice sources

These shape the planned rhythm work (the rhythm plan, steps 1–14):
an accented first beat, a chosen tempo, the subdivision heard under the
pulse, the eight one-beat «words», rhythm dictation, a wrong bar to
find, metre by ear. None of it is on main yet: all **planned**.

47. Melby, M. A. (2021). *Bli bedre på å lese rytme. For korsangere.*
    Unpublished three-page guide (PDF). Pulse, the subdivision
    («understrøm»), reading a whole beat at a time. **Theory**
    (practice).

48. Kruse, G. S. (2000). *Hører du? Høyrelære VK1 og VK2.* The source of
    the eight one-beat rhythm «words». Found only second-hand.
    **Theory** (practice).

49. Musicificium, open ear-training material, UiT.
    https://result.uit.no/musicificium/?p=26459 (rhythm cards ordered
    from easy to hard). **Theory** (practice).

50. Norges musikkhøgskole. *Aural training – rhythm* (GEHØR24), course
    description.
    https://nmh.no/en/studyplans/prospectus-2024/elective-courses-202324/aural-training-rhythm
    **Context.**

## 8. Two hands: one rhythm woven of both

**In plain words.** Even skilled players do not run two independent
rhythms, one per hand; they play one combined pattern. Practising each
hand alone first helps little.

**In Gehør.** In the two-hand stages both lines are shown and heard
together, named as one pattern, in the order: together, alternating,
pulse against rhythm, two rhythms, two against three.
(`internal/drill/rhythm.go`)

**Sources**

23. Klapp, S. T., Hill, M. D., Tyler, J. G., Martin, Z. E.,
    Jagacinski, R. J., & Jones, M. R. (1985). On marching to two
    different drummers: Perceptual aspects of the difficulties. *Journal
    of Experimental Psychology: Human Perception and Performance,
    11*(6), 814–827. https://doi.org/10.1037/0096-1523.11.6.814
    **Good.**

24. Klapp, S. T., Nelson, J. M., & Jagacinski, R. J. (1998). Can people
    tap concurrent bimanual rhythms independently? *Journal of Motor
    Behavior, 30*(4), 301–322.
    https://doi.org/10.1080/00222899809601346
    Mastering each hand's rhythm alone did not transfer to both hands
    together; practising together did. **Good.**

25. Summers, J. J., Rosenbaum, D. A., Burns, B. D., & Ford, S. K.
    (1993). Production of polyrhythms. *Journal of Experimental
    Psychology: Human Perception and Performance, 19*(2), 416–428.
    https://doi.org/10.1037/0096-1523.19.2.416
    Skilled and unskilled players alike produce a polyrhythm as one
    integrated sequence. **Good.**

26. Ivry, R. B., & Hazeltine, R. E. (1999). Subcortical locus of
    temporal coupling in the bimanual movements of a callosotomy
    patient. *Human Movement Science, 18*(2–3), 345–375.
    https://doi.org/10.1016/S0167-9457(99)00014-7
    **Good** (a single-patient study; supports the point above).

27. Kelso, J. A. S. (1984). Phase transitions and critical behavior in
    human bimanual coordination. *American Journal of Physiology:
    Regulatory, Integrative and Comparative Physiology, 246*(6),
    R1000–R1004. https://doi.org/10.1152/ajpregu.1984.246.6.R1000
    Moving together (in phase) is the stable pattern; alternating breaks
    down into together as tempo rises. **Good.**

## 9. The circle of fifths, heard

**In plain words.** Listeners hear how far apart two keys are, and
that distance matches the circle of fifths. No study says how the
circle is best taught, so Gehør teaches it as sound, place and sign
together.

**In Gehør.** A cadence sets the home key, a cadence in a neighbour key
follows, and the pupil names the new key on the circle; later lessons
ask the key signature. (`internal/game/circleoffifths.go`,
`internal/game/fifthssignature.go`)

**Sources**

28. Krumhansl, C. L., & Kessler, E. J. (1982). Tracing the dynamic
    changes in perceived tonal organization in a spatial representation
    of musical keys. *Psychological Review, 89*(4), 334–368.
    https://doi.org/10.1037/0033-295X.89.4.334
    **Good.**

29. Janata, P., Birk, J. L., Van Horn, J. D., Leman, M., Tillmann, B.,
    & Bharucha, J. J. (2002). The cortical topography of tonal
    structures underlying Western music. *Science, 298*(5601),
    2167–2170. https://doi.org/10.1126/science.1076262
    **Good.**

## 10. Coming back each day (design only)

These explain why the game has a daily goal, a streak and a reminder.
They come from consumer research, company experiments and, in one
case, gambling research. They are not evidence that pupils learn more,
and the pitch does not use them, with one exception: since PR #21 the
words that report learning («Endeleg!», a better grade) come before any
luck word, and luck comes on one right answer in twenty
(`internal/game/reward.go`, `luck.go`). That follows 51, a strong
meta-analysis, and the pitch may say so. A teacher who asks about the
streak will get a straight answer: it exists to make short daily
practice (which spacing needs) a habit, and it has freezes so a missed
day is not punished. `docs/learning-loop-research.md` (L7–L11) covers
this in full.

30. Nunes, J. C., & Drèze, X. (2006). The endowed progress effect: How
    artificial advancement increases effort. *Journal of Consumer
    Research, 32*(4), 504–512. https://doi.org/10.1086/500480
    The daily goal starts with 3 of 20 already given.
    (`internal/drill/progress.go` `HeadStart`)

31. Kivetz, R., Urminsky, O., & Zheng, Y. (2006). The goal-gradient
    hypothesis resurrected: Purchase acceleration, illusionary goal
    progress, and customer retention. *Journal of Marketing Research,
    43*(1), 39–58. https://doi.org/10.1509/jmkr.43.1.39

32. Clark, L., Lawrence, A. J., Astley-Jones, F., & Gray, N. (2009).
    Gambling near-misses enhance motivation to gamble and recruit
    win-related brain circuitry. *Neuron, 61*(3), 481–490.
    https://doi.org/10.1016/j.neuron.2008.12.031
    Cited in `internal/game/habit.go` for the «close to the record»
    voice. Keep it out of any school material.

51. Deci, E. L., Koestner, R., & Ryan, R. M. (1999). A meta-analytic
    review of experiments examining the effects of extrinsic rewards on
    intrinsic motivation. *Psychological Bulletin, 125*(6), 627–668.
    https://doi.org/10.1037/0033-2909.125.6.627
    Positive feedback raised intrinsic motivation; tangible rewards
    tied to performance lowered it. Supports medals that report
    competence. **Strong** (meta-analysis), but about motivation, not
    ear training.

52. Lally, P., van Jaarsveld, C. H. M., Potts, H. W. W., & Wardle, J.
    (2010). How are habits formed: Modelling habit formation in the real
    world. *European Journal of Social Psychology, 40*(6), 998–1009.
    https://doi.org/10.1002/ejsp.674

53. Silverman, J., & Barasch, A. (2023). On or off track: How (broken)
    streaks affect consumer decisions. *Journal of Consumer Research,
    49*(6). https://doi.org/10.1093/jcr/ucac029

54. Sailer, M., & Homner, L. (2020). The gamification of learning: A
    meta-analysis. *Educational Psychology Review, 32*, 77–112.
    https://doi.org/10.1007/s10648-019-09498-w

55. Duolingo. *Improving the streak*, and *Duolingo streak research*
    (company blog). https://blog.duolingo.com/improving-the-streak and
    https://blog.duolingo.com/duolingo-streak-research/ A/B tests, not
    peer-reviewed.

---

## 11. The Norwegian context

**The national test.** Admission to the bachelor's programmes in
performing music needs a passed theory and ear test, «Den nasjonale
prøven i teori og gehør», used by NMH, NTNU, UiA, UiB, UiS, UiT and
Barrat Due (NTNU's jazz line runs its own). 90 minutes, 18 tasks, ear
and theory mixed, on your own computer with headphones; every task is a
choice, a drag or a click; 60 of 100 points to pass; a pass counts at
all the schools for that year. `docs/opptaksprove-nmh.md` and PR #20
map its parts against Gehør.

**What its makers found.** Evaluating the test (2022–25), they found it
can be passed mostly on theory points: ear tasks are 63 % of the tasks
but 44 % of the points. 96 first-year students who had passed it (mean
78.7) took the older test with written dictation: under half passed its
ear part. Where they failed most: melody correction (29 % of points),
rhythm dictation (32 %), finding the tonic (44 %), melodic dictation
(53 %). Where they did well: major or minor (84–97 %), metre (90 %),
triad type (75 %). They scored 72 % on chosen answers and 55 % on
written ones. **The selling point**: passing the test and hearing well
in the first year are not the same thing, and the first year asks for
the hearing.

**A new test in 2028.** UiT, UiS and NMH are building a new national
test, ready February 2028, likely with some written answers, separate
pass marks for ear and theory, and difficulty that climbs.

**What college teachers want on day one.** A 2025 survey (78 answers):
most important to hear are time signatures, triads, basic rhythm
figures, major or minor, intervals, melodic direction and intonation.
Gehør trains triads, rhythm figures, major or minor and intervals
today; metre by ear is **planned**.

**The kulturskule.** The 2016 framework plan asks, in music phase 1,
that the pupil «imiterer … rytmemønstre på gehør» and «finner
grunnpulsen i musikken» (p. 51), which is what Gehør's rhythm
programme trains. A new plan came in 2025; check which one a school
follows.

**The Nordic tradition.** Ear training at NMH since the 1970s ties
hearing to real music and to playing. Gehør's piano and real piano
recordings fit that; real recordings of ensemble music are not in the
game.

33. Universitetet i Bergen, Griegakademiet. *Teori- og gehørprøve.*
    https://www.uib.no/grieg/22962/teori-og-gehørprøve — returned 404
    on 2026-12-18; it was seen only through a search summary. Do not
    cite it. That the test is shared rests on 34 and 41 (F1).

34. NTNU. *Teoriprøve, Musikk, utøvende – bachelor.*
    https://www.ntnu.no/studier/bmusp/teoriprove (read 2026-12-18). A
    common minimum for all instruments and genres; a pass elsewhere is
    accepted. **Context.**

35. Norges musikkhøgskule. *Auditions, undergraduate*
    (https://nmh.no/en/apply/auditions-undergraduate), and the demo of
    the national test in Inspera
    (https://opptak.inspera.no/player/?assessmentRunId=165886665&context=exam),
    read 2026-12-18. **Context.**

36. Norsk kulturskoleråd (2016). *Rammeplan for kulturskolen: Mangfold
    og fordypning.* Music, phase 1, p. 51.
    https://www.kulturskoleradet.no/_extension/media/10105/orig/attachment/2016%20Rammeplan%20for%20kulturskolen%20-%20Mangfold%20og%20fordypning%20-%20Norsk%20versjon.pdf
    The quotes are from the rhythm plan; check the page before
    printing. **Context.**

40. Tollefsen, M. M., Lilja, E., & Gaustad, T. (2025). Vurdering av
    gehør- og musikkteorikompetanse i opptaket til høyere
    musikkutdanning. In *Vurderingsformer og tilbakemelding i
    kunstfaglig utdanning* (pp. 29–65). Cappelen Damm Akademisk (open
    access, CC BY). https://doi.org/10.23865/cdf.269.ch2
    The 2017 test evaluated; the figures above. **Context**, and
    **Good** as a study. (First author's initials from the UiT project
    page; the co-authors' initials are unchecked.)

41. UiT. *Opptaksprøvene i gehør og musikkteori* (the national
    project). https://site.uit.no/opptakseksamen/ Includes the
    Scandinavian test analysis (October 2025) and the 2025 staff
    survey:
    https://site.uit.no/opptakseksamen/wp-content/uploads/sites/516/2025/10/analyse-av-opptaksprover-fra-andre-skandinaviske-land-sept-25-1.pdf
    and
    https://site.uit.no/opptakseksamen/wp-content/uploads/sites/516/2025/10/Rapport-fra-sporreundersokelse-var25-hjemmesideversjon-1.pdf
    **Context.**

42. UiA. *Gehør- og teoriprøve*, with a reading list.
    https://www.uia.no/studier/soknad-og-opptak/musikkstudier/gehor-og-teoriprove.html
    **Context.**

43. Slette, A. M. (2023). Hørelære- og gehørtreningsfaget ved Norges
    musikkhøgskole: Utvikling av fagdidaktisk identitet. In *Høyere
    musikkutdanning: Historiske perspektiver* (pp. 91–111). Cappelen
    Damm Akademisk (NOASP). https://doi.org/10.23865/noasp.199.ch5
    **Context.** (Author's initials unchecked.)

44 is not used.

## To check before quoting

- `internal/drill/rhythm.go` cites «Univ. of Washington, internal pulse»
  for the claim that holding the pulse is the hard part of reading
  rhythm. No paper was found behind it. Find the source or drop the
  claim.
- `internal/game/habit.go` cites «Duolingo's streak and freeze trials».
  Those are company blog posts (55), not research; keep them out of the
  pitch.
- The LK20 curricula for the music, dance and drama programme
  (udir.no) were not checked for the word «gehør». Read the current
  plans before claiming a curriculum fit.
- Pavlik et al. (2013): only the abstract was checked.
- Initials for Tollefsen's co-authors (40), Slette (43) and Nichols &
  Springer (46), and the page in the kulturskule plan (36): taken from
  other notes, not from the documents themselves.
- Syllables: in Gehør «ta-ka» is two eighths and sixteenths are
  «ti-ki-ti-ki»; in Melby's guide «ta-ka-ta-ka» is four sixteenths. A
  teacher coming from that guide will notice. An open choice in the
  rhythm plan.
