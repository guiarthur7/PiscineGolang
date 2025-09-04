package piscine

func Index(s, ToFind string) int {
	long_s := len(s)
	long_t := len(ToFind)

	if toFindLen == 0 {
		return 0 
	}
	if toFindLen > sLen {
		return -1
	}
	for i := 0; i <=long_s - long_t; i++ {
		if s[i:i+len(ToFind)] == ToFind {
			return i
		}
	}
}
