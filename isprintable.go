package piscine

func IsPrintable(s string) bool {
	for _, c := range s {
		if c < '!' || rune(c) > 126 {
			return false
		}
	}
	return true
}
