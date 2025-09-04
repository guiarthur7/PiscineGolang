package piscine

func Compare(a, b string) int {
	cha := []rune(a)
	chb := []rune(b)

	min := len(cha)
	if len(chb) < min {
		min = len(chb)
	}

	for i := 0; i < min; i++ {
		if cha[i] < chb[i] {
			return -1
		}
		if cha[i] > chb[i] {
			return 1
		}
	}
	if len(cha) < len(chb) {
		return -1
	} else if len(cha) > len(chb) {
		return 1
	}

	return 0
}
