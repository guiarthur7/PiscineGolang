package piscine

func AlphaCount(s string) int {
	ch := []s
	cpt := 0
	for _, i := range ch {
		if ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' {
			cpt += 1
		}
	}
}
