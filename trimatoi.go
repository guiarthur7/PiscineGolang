package piscine

func TrimAtoi(s string) int {
	signe := 1
	index_s := -1
	index_c := -1

	for i, c := range s {
		if c == '-' && index_s == -1 {
			index_s = i
			break
		}
	}
	for k, a := range s {
		if a >= '0' && a <= '9' && index_c == -1 {
			index_c = k
		}
	}
	res := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			res = 10*res + int(c-'0')
		}
	}
	if index_s != -1 && index_s < index_c {
		signe = -1
	}
	return res * signe
}
