package main

import (
	"encoding/hex"
	"testing"
)

func TestCheckSum(t *testing.T) {
	// the sha256 of "abc" (FIPS 180-2, appendix B.1)
	const abc = "ba7816bf8f01cfea414140de5dae2223" +
		"b00361a396177a9cb410ff61f20015ad"
	if err := checkSum([]byte("abc"), abc); err != nil {
		t.Errorf("the right sum: %v", err)
	}
	if err := checkSum([]byte("abd"), abc); err == nil {
		t.Error("a wrong sum was taken")
	}
}

// The pinned sum is a whole sha256 in lower-case hex, as checkSum
// writes the one it gets: else no archive could ever match it.
func TestPinnedSumIsWellFormed(t *testing.T) {
	b, err := hex.DecodeString(sourceSHA256)
	if err != nil || len(b) != 32 {
		t.Fatalf("sourceSHA256 %q is not a sha256 in hex", sourceSHA256)
	}
	if hex.EncodeToString(b) != sourceSHA256 {
		t.Errorf("sourceSHA256 %q is not in lower case", sourceSHA256)
	}
}
