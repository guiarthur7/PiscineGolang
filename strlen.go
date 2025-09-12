package piscine

func StrLen(s string) int {
	cpt := 0
	for i := 0; i < len(s)-1; i++ {
		cpt += 1
	}
	return cpt
}
