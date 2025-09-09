package piscine

func Doop(a int, b int, c string) int {
	if c == "+" {
		return a + b
	}
	if c == "-" {
		return a - b
	} 
	if c == "*" {
		return a * b
	}
	if c == "/" {
		return a / b
	}
	if c == "%" {
		return a % b
	}
	return 0
}
