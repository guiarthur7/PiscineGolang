package piscine

func TrimAtoi(s string) int {
	signe := 1
	for _, c := range s {
		if c == '-' {
			signe = -1
		}
	}
	res := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			res = 10*res + int(c-'0')
		}
	}
	return res * signe
}
