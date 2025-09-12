package piscine

func BasicAtoi(s string) int {
	res := 0
	for _, r := range s {
		res = 10*res + int(r-'0')
	}
	return res
}
