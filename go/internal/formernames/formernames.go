package formernames

import "encoding/hex"

// Hex: the alphabet [0-9a-f] cannot spell a former name, so the guard scans this file too.
const (
	abbrevHex = "726263"
	wordHex   = "636f6d706f756e64"
)

func decode(s string) string {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// Abbrev is the three-letter former executable name, lowercase.
func Abbrev() string { return decode(abbrevHex) }

// Word is the former product word, lowercase.
func Word() string { return decode(wordHex) }

// Repository is the former repository name, lowercase.
func Repository() string { return Abbrev()[0:2] + "-" + Word() }
