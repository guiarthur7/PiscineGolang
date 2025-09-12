package piscine

func Sag(a *int, b *int) {
	c := *a
	d := *b
	*a = c
	*b = d
}
