package piscine

func AlphaCount(s string) int {
	cpt := 0
	for _, ch := range s {
		if ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' {
			cpt += 1
		}
	}
	return cpt
}
