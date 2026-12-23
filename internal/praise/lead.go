package praise

// Lead is the one thing said before the name of what was heard, with a
// comma, after a right answer: never two or three in a row.
type Lead int

// The leads, in the order of LeadOrder.
const (
	LeadNone      Lead = iota
	LeadRecord         // «Ny rekord!»
	LeadAtLast         // «Endeleg!»: right on one usually got wrong
	LeadGradeUp        // «No fekk du ein 5-ar!»
	LeadJackpot        // luck ×10
	LeadGold           // «Gull!»: the combo has just reached gold
	LeadElectric       // «Du er elektrisk!»
	LeadFive           // luck ×5, «Rått!»
	LeadTriple         // luck ×3, «Knallbra!» or «Trippel!»
	LeadDouble         // luck ×2, «Flott!»
	LeadRhyme          // a word rhyming with the name
	LeadChase          // «Rekordjakt»: the record is near
	LeadMilestone      // the praise of a run (Cheer)
)

// LeadOrder is which lead wins when more than one holds, first first: a
// new record, else what this answer tells of learning (Endeleg!, a
// better grade), else the jackpot, gold, the electric streak, the lesser
// luck, the rhyme, the chase of the record, else the praise of a run.
// Until 2026-12-18 luck and gold came before the learning words and often
// took their place: feedback that says something about competence keeps
// the wish to learn, and random points do not (Deci, Koestner & Ryan
// 1999; docs/learning-loop-research.md, recommendation 2). To go back,
// move LeadJackpot and LeadGold above LeadAtLast.
var LeadOrder = []Lead{
	LeadRecord,
	LeadAtLast,
	LeadGradeUp,
	LeadJackpot,
	LeadGold,
	LeadElectric,
	LeadFive,
	LeadTriple,
	LeadDouble,
	LeadRhyme,
	LeadChase,
	LeadMilestone,
}

// Moment is what is known of a right answer when its lead is picked.
type Moment struct {
	Record    bool // it beat the record, by one worth a word
	Chase     bool // it brought the record near
	Struggled bool // the shape is usually got wrong (before this answer)
	GradeUp   int  // the shape's new grade, if this lifts it; else 0
	Luck      Luck
	Streak    int     // right in a row, this one counted
	Thinking  float64 // seconds from the tones to the answer
	// «Du er elektrisk!» has been said in this run: once a run
	ElectricSaid bool
	Rhyme        bool // a rhyme on the name may be said
	// how many times luck ×3 has led the praise before (TripleWord)
	Tripled int
}

// TripleWord is what is said of luck ×3: «Knallbra!» and «Trippel!» in
// turn (the user, 2026-12-23). In turn and not by chance: the next word
// is then always the other one, and no number is drawn for it.
func (m Moment) TripleWord() string {
	if m.Tripled%2 == 1 {
		return "Trippel!"
	}
	return Triple.Word()
}

// PickLead is the first lead in LeadOrder that holds; LeadNone if none
// does.
func PickLead(m Moment) Lead {
	for _, l := range LeadOrder {
		if m.holds(l) {
			return l
		}
	}
	return LeadNone
}

// holds reports whether lead l may be said of the moment.
func (m Moment) holds(l Lead) bool {
	switch l {
	case LeadRecord:
		return m.Record
	case LeadAtLast:
		return m.Struggled
	case LeadGradeUp:
		return m.GradeUp >= 2
	case LeadJackpot:
		return m.Luck == Jackpot
	case LeadGold:
		// gold is a combo of ×4
		return Combo(m.Streak) == 4 && Combo(m.Streak-1) < 4
	case LeadElectric:
		// rare: a long run, answered in a flash
		return electric(m.Streak, m.Thinking) && !m.ElectricSaid
	case LeadFive:
		return m.Luck == Five
	case LeadTriple:
		return m.Luck == Triple
	case LeadDouble:
		return m.Luck == Double
	case LeadRhyme:
		return m.Rhyme
	case LeadChase:
		return m.Chase
	case LeadMilestone:
		return Cheer(m.Streak) != ""
	}
	return false
}
