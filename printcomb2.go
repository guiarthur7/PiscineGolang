package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
    for x := '0'; x <= '8'; x++ {
        for y := '0'; y <= '9'; y++ {
            for i := '0'; i <= '8'; i++ {
                for j := i + 1; j <= '9'; j++ {
                    z01.PrintRune(x)
                    z01.PrintRune(y)
                    z01.PrintRune(' ')
                    z01.PrintRune(i)
                    z01.PrintRune(j)
                    if i != '8' || j != '9' {
                        z01.PrintRune(',')
                        z01.PrintRune(' ')
                    }
                }
            }
        }
    }
    z01.PrintRune('\n')
}
