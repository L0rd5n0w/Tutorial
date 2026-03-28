package main

import "fmt"

type person struct {
	name string
	age int
	pet string
}

func main() {
	julia := person {
		name: "julia",
		age: 89,
		pet: "wolves",
	}
	fmt.Println("age:",julia.age, "pet:",julia.pet, "name:",julia.name)

	var bob person
	bob.pet = "goldfish"
	bob.age = 190
	bob.name = "Robert"
	fmt.Println(bob)
}