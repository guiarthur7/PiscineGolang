package piscine

func Capitalize(s string) string {
	tab := []rune(s)
	for i, c := range tab {
		if c == ' ' || c == '+' {
			tab[i+1] = c + 32
		}
	}
	res = ""
	for i := 0; i <= len(tab){
		res = res + tab[i]
	}
	return res
}
