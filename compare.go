package piscine

func Compare(a, b string) int {
	cha := []rune(a)
	chb := []rune(b)
	longa := len(cha)
	longb := len(chb)
	if longa == longb {
		return 0
	}
	if longa < longb {
		return -1
	} else {
		return 1
	}
}
