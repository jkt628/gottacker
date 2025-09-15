package gottacker

import (
	"encoding/hex"
	"regexp"
)

var nonprintable = regexp.MustCompile(`[^[:print:]]`)

func PrintableValue(h string) string {
	s, err := hex.DecodeString(h)
	if err != nil {
		return ""
	}
	return nonprintable.ReplaceAllString(string(s), " ")
}
