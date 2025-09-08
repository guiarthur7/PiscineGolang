package piscine

func ConcatParams(args []string) string {
	tab := make([]string, len(args))
	for i := 0; i < len(args); i++ {
		tab[i] = args[i]
	}
	res := ""
	for j := 0; j < len(tab); j++ {
		res += tab[j]
		if j < len(tab)-1 {
			res += "\n"
		}
	}
	return res
}
