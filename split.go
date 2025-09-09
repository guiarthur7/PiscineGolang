package piscine

func Split(s, sep string) []string {
	var result []string
	mot := ""
	for i := 0; i < len(s)-len(sep); i++ {
		if string(s[i:i+len(sep)]) == sep {
			result = append(result, mot)
			mot = ""
			i += len(sep) - 1
		} else {
			mot += string(s[i])
		}
	}
	for x := len(s) - len(sep); x < len(s); x++ {
		mot += string(s[x])
	}
	result = append(result, mot)
	return result
}
