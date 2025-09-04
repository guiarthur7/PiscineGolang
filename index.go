package piscine

func Index(s, ToFind string) int {
	long_s := len(s)
	long_t := len(ToFind)

	if long_t == 0 {
		return 0
	}
	if long_t > long_s {
		return -1
	}
	for i := 0; i <= long_s-long_t; i++ {
		if s[i:i+len(ToFind)] == ToFind {
			return i
		}
	}
	return -1
}
