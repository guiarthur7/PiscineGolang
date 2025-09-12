package piscine

func StrRev(s string) string {
	ch := ""
	for i := len(s) - 1; i > 0; i-- {
		ch += string(s[i])
	}
	return ch + string(s[0])
}
