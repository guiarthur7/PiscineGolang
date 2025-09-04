package piscine 

func IsUpper(s string) bool {
	for _, c := range s {
		if c <= "z" && c >= "a" {
			return False
		}
	}
	return True
}
