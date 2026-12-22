package main

// GET /elev.json?spelar=@<account id>: what a teacher sees of one pupil.
// The game's server asks for it on the teacher's behalf, once it knows
// that the pupil is in the teacher's class (cmd/server/classes.go).

import (
	"net/http"
	"time"
)

// pupil is how much one pupil has answered and when, and each kind of
// question. The first two are left out when there are no answers.
type pupil struct {
	Answers int         `json:"tal"`
	First   string      `json:"fyrst,omitempty"` // RFC 3339, in UTC
	Last    string      `json:"sist,omitempty"`
	Kinds   []pupilKind `json:"slag"`
}

type pupilKind struct {
	Name   string       `json:"namn"`
	Right  int          `json:"rett"`
	All    int          `json:"alle"`
	Shapes []pupilShape `json:"former"`  // those that were asked
	MixUps []pupilMixUp `json:"blandar"` // the most common
}

type pupilShape struct {
	Name    string `json:"namn"`
	Right   int    `json:"rett"`
	All     int    `json:"alle"`
	Percent int    `json:"prosent"`
}

type pupilMixUp struct {
	Heard    string `json:"av"`
	Answered string `json:"med"`
	Times    int    `json:"gonger"`
}

// pupilMixUps is how many mix-ups of each kind the teacher sees.
const pupilMixUps = 5

func (s site) pupil(w http.ResponseWriter, r *http.Request) {
	player := r.URL.Query().Get("spelar")
	if player == "" { // that would be all of them together
		http.Error(w, "kven?", http.StatusBadRequest)
		return
	}
	writeJSON(w, pupilOf(s.analyse(player)))
}

// pupilOf takes from the analysis what a teacher sees.
func pupilOf(a *analysis) pupil {
	out := pupil{Answers: a.Answers, Kinds: []pupilKind{}}
	if a.Answers > 0 {
		out.First = a.First.UTC().Format(time.RFC3339)
		out.Last = a.Last.UTC().Format(time.RFC3339)
	}
	for _, k := range a.Kinds {
		out.Kinds = append(out.Kinds, pupilKindOf(k))
	}
	return out
}

func pupilKindOf(k *kindStats) pupilKind {
	out := pupilKind{Name: k.Name,
		Right: k.Share.Right, All: k.Share.All,
		Shapes: []pupilShape{}, MixUps: []pupilMixUp{}}
	for _, s := range k.Shapes {
		if s.Share.All > 0 {
			out.Shapes = append(out.Shapes, pupilShape{s.Name,
				s.Share.Right, s.Share.All, s.Share.Percent()})
		}
	}
	for _, m := range k.MixUps[:min(len(k.MixUps), pupilMixUps)] {
		out.MixUps = append(out.MixUps, pupilMixUp(m))
	}
	return out
}
