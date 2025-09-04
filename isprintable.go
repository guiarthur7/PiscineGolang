package piscine

func IsPrintable(s string) bool {
	for _, c in := range s {
		if c < '!' && rune(c) == 127 {
			return false
		}
	}
	return true
}
