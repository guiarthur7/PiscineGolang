package piscine

func CountIf(f func(string) bool, tab []string) int {
	cpt := 0
	for _, c := range tab {
		if f(c) {
			cpt += 1
		}
	}
	return cpt
}
