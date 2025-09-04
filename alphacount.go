package piscine

func AlphaCount (s string) int {
	ch := []rune(s)
	cpt = 0
	alphabet := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alpha := []alphabet
	for _, c := range ch {
		if strings.ContainsRune(alphabet, c) {
		cpt +=1
		}
	}
	return cpt
}
