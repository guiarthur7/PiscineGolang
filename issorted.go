package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	for i := 0; i < len(a); i++ {
		if f(tab[i], tab[i+1]) > 0 {
			return true
		} else {
			return false
		}
	}
}
