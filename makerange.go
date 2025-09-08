package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	tab := make([]int, max-min)
	cpt := 0
	for i := min; i < max; i++ {
		tab[cpt] = i
		cpt += 1
	}
	return tab
}
