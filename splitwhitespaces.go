package piscine

func SplitWhiteSpaces(s string) []string {
	tab := []string{}
	mot := ""
	for _, c := range s {
		if c == ' ' {
			if mot != "" {
				tab = append(tab, mot)
				mot = ""
			}
		} else {
			mot += string(c)
		}
	}
	if mot != "" {
		tab = append(tab, mot)
	}
	return tab
}
