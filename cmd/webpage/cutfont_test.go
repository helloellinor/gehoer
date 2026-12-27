package main

import (
	"os"
	"testing"

	"gehoer/internal/localization"
)

// The texts' fonts keep every letter the texts use, and are much smaller.
func TestCutFont(t *testing.T) {
	for _, name := range textFonts {
		whole, err := os.ReadFile("../../assets/fonts/hus/" + name)
		if err != nil {
			t.Fatal(err)
		}
		cut, err := cutFont(whole, localization.Letters)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(cut) > len(whole)/3 {
			t.Errorf("%s: %d bytes of %d", name, len(cut), len(whole))
		}
		if m := lettersMissing(cut); len(m) > 0 {
			t.Errorf("%s lacks %q", name, m)
		}
	}
}

// A font cut to too few letters is found out.
func TestLetterMissing(t *testing.T) {
	whole, err := os.ReadFile("../../assets/fonts/hus/Ubuntu-R.ttf")
	if err != nil {
		t.Fatal(err)
	}
	cut, err := cutFont(whole, []rune("abc"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := readTTF(whole)
	if err != nil {
		t.Fatal(err)
	}
	if sameLetters(f, cut, []rune("abc")) != nil {
		t.Error("a, b and c are there")
	}
	if sameLetters(f, cut, []rune("abcø")) == nil {
		t.Error("ø is missing, and was not missed")
	}
	if len(lettersMissing(cut)) == 0 {
		t.Error("most letters are missing, and were not missed")
	}
}
