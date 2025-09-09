package piscine

func Map(f func(int) bool, a []int) []bool {
	tab := []bool{}
	for _, c := range a {
		tab = append(tab, f(c))
	}
	return tab
}
