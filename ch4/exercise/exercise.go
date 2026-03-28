package main

import (
	"fmt"
	//"math/rand"
)

/*func main() {
	s := make([]int, 100)
	for i := 0; i < 100; i++ {
		r := rand.Intn(45)
		s[i] = r
	}
	fmt.Println(s, len(s))
	for _, v := range s {
		switch {
		case v%2 == 0 && v%3 == 0:
			fmt.Println(v, "Six!")
		case v%2 == 0:
			fmt.Println(v, "Two!")
		case v%3 == 0:
			fmt.Println(v, "Three!")
		default:
			fmt.Println(v, "Nevermind")
		}
	}
}*/

func main() {
	var total int

	for i := 0; i < 10; i++ {
		total := total + i
		fmt.Println(total)
	}
	fmt.Println(total)
}