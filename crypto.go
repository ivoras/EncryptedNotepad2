package main

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ProtonMail/gopenpgp/v3/crypto"
)

// EncryptText encrypts plaintext using OpenPGP symmetric encryption with a password.
// Returns ASCII-armored encrypted text compatible with standard OpenPGP tools.
func EncryptText(plaintext string, password []byte) (string, error) {
	pgp := crypto.PGP()

	encHandle, err := pgp.Encryption().
		Password(password).
		Compress().
		New()
	if err != nil {
		return "", err
	}

	pgpMessage, err := encHandle.Encrypt([]byte(plaintext))
	if err != nil {
		return "", err
	}

	armored, err := pgpMessage.ArmorBytes()
	if err != nil {
		return "", err
	}

	return string(armored), nil
}

// DecryptText decrypts ASCII-armored OpenPGP encrypted text using a password.
// Returns the plaintext content.
func DecryptText(encryptedText string, password []byte) (string, error) {
	pgp := crypto.PGP()

	decHandle, err := pgp.Decryption().
		Password(password).
		New()
	if err != nil {
		return "", err
	}

	pgpMessage, err := crypto.NewPGPMessageFromArmored(encryptedText)
	if err != nil {
		return "", err
	}

	decrypted, err := decHandle.Decrypt(pgpMessage.Bytes(), crypto.Auto)
	if err != nil {
		return "", err
	}

	return string(decrypted.Bytes()), nil
}

// PasswordScore is a length-and-diversity estimate of password strength.
type PasswordScore struct {
	Bits    float64
	Percent int    // 0–100, scaled against ~80 bits
	Label   string // Empty, Weak, Fair, Good, Strong
	Rank    int    // 0–4
}

const (
	passwordRankEmpty  = 0
	passwordRankWeak   = 1
	passwordRankFair   = 2
	passwordRankGood   = 3
	passwordRankStrong = 4
)

var passwordRankLabels = [...]string{"Empty", "Weak", "Fair", "Good", "Strong"}

// ScorePassword estimates entropy from length and character-class diversity.
func ScorePassword(pw string) PasswordScore {
	if pw == "" {
		return PasswordScore{Label: passwordRankLabels[0], Rank: passwordRankEmpty}
	}

	var lower, upper, digit, special bool
	for _, r := range pw {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		default:
			special = true
		}
	}

	charset := 0
	if lower {
		charset += 26
	}
	if upper {
		charset += 26
	}
	if digit {
		charset += 10
	}
	if special {
		charset += 33
	}
	if charset < 2 {
		charset = 2
	}

	n := utf8.RuneCountInString(pw)
	bits := float64(n) * math.Log2(float64(charset))

	rank := passwordRankWeak
	switch {
	case bits >= 60 && n >= 12:
		rank = passwordRankStrong
	case bits >= 40 && n >= 10:
		rank = passwordRankGood
	case bits >= 28 && n >= 8:
		rank = passwordRankFair
	}

	percent := int(math.Round(bits * 100 / 80))
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if n > 0 && percent == 0 {
		percent = 5
	}

	return PasswordScore{
		Bits:    bits,
		Percent: percent,
		Label:   passwordRankLabels[rank],
		Rank:    rank,
	}
}

// PasswordMeetsMinimum reports whether pw satisfies the configured floor.
// min is one of "off", "fair", "good", "strong" (case-insensitive).
func PasswordMeetsMinimum(pw, min string) bool {
	if pw == "" {
		return false
	}
	need := passwordRankWeak
	switch strings.ToLower(strings.TrimSpace(min)) {
	case "", "off", "weak":
		need = passwordRankWeak
	case "fair":
		need = passwordRankFair
	case "good":
		need = passwordRankGood
	case "strong":
		need = passwordRankStrong
	}
	return ScorePassword(pw).Rank >= need
}
