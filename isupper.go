package piscine 

func IsUpper(s string) bool {
	tab := []s
	for _, c := range tab {
		if c <= 122 && c >= 97 {
			return False
		}
	}
	return True
}
