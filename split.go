package piscine

func Split(s, sep string) []string {
	var result []string
	mot := ""
	for i := 0; i < len(s); i++ {
		mot += string(s[i])
		if mot == sep {
			result = append(result, mot)
			mot = ""
		}
	}
	result = append(result, mot)
	return result
}
