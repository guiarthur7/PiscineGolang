package piscine

func Capitalize(s string) string {
	tab := []rune(s)
	for i := 0; i < len(tab); i++ {
		if i == 0 || IsAlpha(string(tab[i-1])) == false {
			if tab[i] >= 'a' && tab[i] <= 'z' {
				tab[i] -= 32
			}
		} else {
			if tab[i] >= 'A' && tab[i] <= 'Z' {
				tab[i] += 32
			}
		}
	}
	return string(tab)
}
