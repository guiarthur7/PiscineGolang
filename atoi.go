package piscine

func Atoi(s string) int {
	res := 0
	signe := 1
	if len(s) == 0 {
		return 0
	}
	if s[0] == '-' {
		signe = -1
		s = s[1:]
		if len(s) > 0 && s[0] == '+' {
			return 0
		}
	}
	if len(s) > 0 && s[0] == '+' {
		signe = 1
		s = s[1:]
	}
	if len(s) == 0 {
		return 0
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9') {
			res = 0
			break
		}
		res = 10*res + int(r-'0')
	}
	return res * signe
}
