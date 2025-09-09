package piscine

func Split(s, sep string) []string {
	var result []string
	mot := ""
	for i := 0; i < len(s)-1; i++ {
		if string(s[i:i+len(sep)]) == sep {
			result = append(result, mot)
			mot = ""
			i += len(sep) - 1
		} else {
			mot += string(s[i])
		}
	}
	mot += string(s[len(s)-1])
	result = append(result, mot)
	return result
}
