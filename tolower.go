package piscine

func ToLower(s string) string {
	tab := []rune(s)
	for i, c := range tab {
		if c >= 'A' && c <= 'Z' {
			tab[i] = c + 32
		}
	}
	return string(tab)
}
