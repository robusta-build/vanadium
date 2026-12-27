package hook

import (
	"strings"
	"unicode"
)

const (
	alphabet    = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	bodyOffset  = 3
	totalLength = 19
	freeVersion = "This is the free version, for noncommercial use. Commercial license: https://robusta.build"
)

var licensePrefixes = []string{"VAN", "RBC"}

var reasonWords = map[string]string{
	"prefix":    "it starts with neither VAN nor RBC",
	"length":    "wrong number of characters",
	"character": "a character outside 0-9 and A-Z",
	"check":     "wrong check character",
}

type licenseState struct{ kind, reason string }

// isScriptSpace is the JavaScript `\s` set, which Go's unicode.IsSpace is not.
func isScriptSpace(r rune) bool {
	switch {
	case r >= 0x09 && r <= 0x0D, r == 0x20, r == 0xA0, r == 0x1680, r >= 0x2000 && r <= 0x200A,
		r == 0x2028, r == 0x2029, r == 0x202F, r == 0x205F, r == 0x3000, r == 0xFEFF:
		return true
	}
	return false
}

func normalise(raw string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if isScriptSpace(r) || unicode.Is(unicode.Pd, r) {
			return -1
		}
		return r
	}, raw))
}

// checkCharacter is the Luhn mod 36 check character of body.
func checkCharacter(body string) byte {
	n := len(alphabet)
	factor, sum := 2, 0
	for i := len(body) - 1; i >= 0; i-- {
		addend := factor * strings.IndexByte(alphabet, body[i])
		factor = 3 - factor
		sum += addend/n + addend%n
	}
	return alphabet[(n-sum%n)%n]
}

func readLicense(raw string) licenseState {
	number := normalise(raw)
	if number == "" {
		return licenseState{kind: "absent"}
	}
	if !hasLicensePrefix(number) {
		return licenseState{"refused", "prefix"}
	}
	if len([]rune(number)) != totalLength {
		return licenseState{"refused", "length"}
	}
	tail := number[bodyOffset:]
	for _, r := range tail {
		if strings.IndexRune(alphabet, r) < 0 {
			return licenseState{"refused", "character"}
		}
	}
	if checkCharacter(tail[:len(tail)-1]) != tail[len(tail)-1] {
		return licenseState{"refused", "check"}
	}
	return licenseState{kind: "valid"}
}

func hasLicensePrefix(number string) bool {
	for _, p := range licensePrefixes {
		if strings.HasPrefix(number, p) {
			return true
		}
	}
	return false
}

func interactive(env Env) bool {
	if v, _ := env("CLAUDE_CODE_ENTRYPOINT"); strings.HasPrefix(v, "sdk-") {
		return false
	}
	ci, ok := env("CI")
	if !ok {
		return true
	}
	ci = strings.ToLower(ci)
	return ci == "0" || ci == "false"
}

func reminderText(state licenseState) string {
	if state.kind == "refused" {
		return "vanadium: the configured license number is refused (" + reasonWords[state.reason] + "). " + freeVersion
	}
	return "Vanadium is the free version, for noncommercial use. Commercial license: https://robusta.build"
}
