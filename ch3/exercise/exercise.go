package main

import "fmt"

func main() {
	greetings := []string{"Hello", "Hola", "नमस्कार", "こんにちは","Привіт"}
	fmt.Println(greetings)
	g1 := greetings[:2]
	fmt.Println(g1)
	g2 := greetings[1:4]
	fmt.Println(g2)
	g3 := greetings[3:]
	fmt.Println(g3)

	var message string = "Hi 👩 and 👨"
	fmt.Println(message, "\n")

	type Employee struct {
		firstName string
		lastName string
		id int
	}

	keyes := Employee {
		id: 07,
	}
	fmt.Println(keyes,"\n")
	
	kyle := Employee {
		firstName: "Anderson",
		lastName: "Kyle",
		id: 21,
	}
	fmt.Println(kyle,"\n")

	var bob Employee
	bob.lastName = "Robert"
	bob.firstName = "Kessian"
	bob.id = 76

	fmt.Println(bob)
}
