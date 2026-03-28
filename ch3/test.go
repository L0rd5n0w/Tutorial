package main

import "fmt"

func main() {
	x := []string{ "1", "2", "3", "4"}
	y := make([]string, 4)
	num := copy(y, x)
	fmt.Println(y, num)

	p := x[:2]
	p[1] = "0"
	fmt.Println(p)
	e := make([]int, 5)
	e[0] = 4
	e[1] = 6
	e[3] = 1
	e = append(e, 9)
	fmt.Println(e[4], cap(e))
}
