package main

import "fmt"

/*func main() {
	x := 10
	pointerToX := &x
	fmt.Println(pointerToX)
	fmt.Println(*pointerToX)
	z := 5 + * pointerToX
	fmt.Println(z)

	var x *int
	fmt.Println(x == nil)
	fmt.Println(x)

	var x = new(int)
	fmt.Println(x == nil)
	fmt.Println(*x)

	x := 10
	var pointerToX *int
	pointerToX = &x
	fmt.Println(pointerToX)
	fmt.Println(x)
}*/

/*func failedUpdate(g *int) {
	x := 10
	g = &x
}

func main() {
	var f *int
	failedUpdate(f)
	fmt.Println(f)
}*/

func failedUpdate(px *int) {
	x2 := 20
	px = &x2
	//*px = x2
}

func update(px *int) {
	*px = 20
}

func main() {
	x := 10
	failedUpdate(&x)
	fmt.Println(x)
	update(&x)
	fmt.Println(x)
}