package main

import "fmt"

type Person struct {
	FirstName string
	LastName string
	Age int
}

/*func MakePerson(firstName, lastName string, age int) Person {
	return Person{
		FirstName: firstName,
		LastName: lastName,
		Age: age,
	}
}

func MakePersonPointer(firstName, lastName string, age int) *Person {
	
	return &Person{
		FirstName: firstName,
		LastName: lastName,
		Age: age,
	}
}

func main() {
	mp := MakePerson("Anifowose", "Ibikunle", 38)
	fmt.Println(mp)
	mpp := MakePersonPointer("Penny", "Spielberg", 49)
	fmt.Println(mpp)
}*/

/*func UpdateSlice(ils []string, pl string) {
	ils[3] += pl
	fmt.Println("After changes:",ils)
}

func GrowSlice(gils []string, gpl string) {
	gils = append(gils, gpl)
	fmt.Println("After Growing:", gpl)
}

func main() {
	re := make([]string, 4, 10)
	//re = []string{"i", "can", "not"}
	fmt.Println("Before Update:", re)
	UpdateSlice(re, "know")
	//fmt.Println("After Update",re)
	fmt.Println("Before Update:", re)
	GrowSlice(re, "knew")

	//fmt.Println("After growing:", re)

}*/

func main() {
	s := make([]Person, 10000000, 10000000)
	craig := Person{
		LastName: "Sanjay",
		FirstName: "Craig",
		Age: 21,
	}
	for i := 0; i < 10000000; i++ {
		s[i] = craig
	}
	fmt.Println(s)
}