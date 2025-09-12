package piscine

func BasicAtoi2(s string) int {
	res := 0
	for _, r := range s {
		if r == ' ' {
			res = 0
			break
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			res = 0
			break
		}
		res = 10*res + int(r-'0')
	}
	return res
}
