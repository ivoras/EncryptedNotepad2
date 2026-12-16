package main

import "testing"

func TestScorePasswordEmpty(t *testing.T) {
	s := ScorePassword("")
	if s.Rank != passwordRankEmpty || s.Label != "Empty" {
		t.Fatalf("empty: %+v", s)
	}
}

func TestScorePasswordRanks(t *testing.T) {
	cases := []struct {
		pw       string
		minRank  int
		maxRank  int
		notEmpty bool
	}{
		{"abc", passwordRankWeak, passwordRankWeak, true},
		{"password1", passwordRankFair, passwordRankGood, true},
		{"Tr0ub4dor&3xx", passwordRankGood, passwordRankStrong, true},
		{"correct-Horse-Battery-Staple-99!", passwordRankStrong, passwordRankStrong, true},
	}
	for _, c := range cases {
		s := ScorePassword(c.pw)
		if s.Rank < c.minRank || s.Rank > c.maxRank {
			t.Errorf("%q: rank %d (%s, %.1f bits) want %d-%d", c.pw, s.Rank, s.Label, s.Bits, c.minRank, c.maxRank)
		}
		if c.notEmpty && s.Percent <= 0 {
			t.Errorf("%q: expected positive percent, got %d", c.pw, s.Percent)
		}
	}
}

func TestPasswordMeetsMinimum(t *testing.T) {
	if PasswordMeetsMinimum("", "off") {
		t.Fatal("empty should never meet minimum")
	}
	if !PasswordMeetsMinimum("abc", "off") {
		t.Fatal("any non-empty should meet off")
	}
	if PasswordMeetsMinimum("abc", "strong") {
		t.Fatal("weak password should not meet strong")
	}
	if !PasswordMeetsMinimum("correct-Horse-Battery-Staple-99!", "strong") {
		t.Fatal("long mixed password should meet strong")
	}
	if !PasswordMeetsMinimum("password1", "fair") && ScorePassword("password1").Rank >= passwordRankFair {
		t.Fatal("fair password should meet fair")
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	pw := []byte("test-pass-123")
	plain := "hello, encrypted notepad\nsecond line"
	armored, err := EncryptText(plain, pw)
	if err != nil {
		t.Fatal(err)
	}
	if armored == "" || armored == plain {
		t.Fatal("expected armored ciphertext")
	}
	got, err := DecryptText(armored, pw)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("got %q want %q", got, plain)
	}
	if _, err := DecryptText(armored, []byte("wrong")); err == nil {
		t.Fatal("expected error for wrong password")
	}
}
