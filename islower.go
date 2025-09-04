package piscine

func IsLower(s string) bool {
	for _, c := range s {
		if c < 'Z' || c > 'A' {
			return false
		}
	}
	return true
}
