package piscine

func Split(s, sep string) []string {
	var result []string
	word := ""

	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			result = append(result, word)
			word = ""
		} else {
			word += string(s[i])
		}
	}
	result = append(result, word)
	return result
}
