package main

import (
	//"errors"
	//"os"
	//"fmt"
//	"sort"
	//"strconv"
)

/*func addTo(base int, vals ...int) []int {
	out := make([]int, 0, len(vals))
	for _, v := range vals {
		out = append(out, base+v)
	}
	return out
}

func main() {
	fmt.Println(addTo(3))
	fmt.Println(addTo(3, 2))
	fmt.Println(addTo(3, 2, 4, 6, 8))
	a := []int{4, 3}
	fmt.Println(addTo(3, a...))
	fmt.Println(addTo(3, []int{1, 2, 3, 4, 5}...))
}*/

/*func divAndRemainder(num, denom int) (int, int, error) {
	if denom == 0 {
		return 0, 0, errors.New("cannot divide by zero")
	}
	return num / denom, num % denom, nil
}*/

/*func divAndRemainder(num, denom int) (result, remainder int, err error) {
	if denom == 0 {
		err = errors.New("cannot divide by zero")
		return result, remainder, err
	}
	result, remainder = num / denom, num % denom
	return result, remainder, err
}*/

/*func divAndRemainder(num, denom int) (result, remainder int, err error) {
	// assign some values
	result, remainder =20, 30
	if denom == 0 {
		return 0, 0, errors.New("cannot divide by zero")
	}
	return num / denom, num % denom, nil
}*/

/*func divAndRemainder(num, denom int) (result, remainder int, err error) {
	if denom == 0 {
		err = errors.New("cannot divide by zero")
		return
	}
	result, remainder = num / denom, num % denom
	return
}

func main() {
	div, re, err := divAndRemainder(5, 2)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(div, re)
}*/

/*func f1(a string) int {
	return len(a)
}

func f2(a string) int {
	total := 0
	for _, v := range a {
		//fmt.Println(string(v))
		total += int(v)
		//fmt.Println("Your V:", total, v)
	}
	return total
}

func main() {
	var myFuncVariable func(string) int
	myFuncVariable = f1
	result := myFuncVariable("hello")
	fmt.Println(result)

	myFuncVariable = f2
	result = myFuncVariable("hello")
	fmt.Println(result)
}*/

/*func add(i, j int) int {return i + j}
func sub(i, j int) int {return i - j}
func mul(i, j int) int {return i * j}
func div(i, j int) int {return i / j}

type opFuncType func(int, int) int

var opMap = map[string]opFuncType{
	"+": add,
	"-": sub,
	"*": mul,
	"/": div,
}

func main() {
	expressions := [][]string {
		{"2", "+", "3"},
		{"2", "+", "3"},
		{"2", "+", "3"},
		{"2", "+", "3"},
		{"2", "+", "3"},
		{"two", "+", "three"},
		{"5"},
	}

	for _, expression := range expressions {
		if len(expression) != 3 {
			fmt.Println("invalid expression:", expression)
			continue
		}
		p1, err := strconv.Atoi(expression[0])
		if err != nil {
			fmt.Println(err)
			continue
		}
		op := expression[1]
		opFunc, ok := opMap[op]
		if !ok  {
			fmt.Println("unsupported operator:", op)
			continue
		}
		p2, err := strconv.Atoi(expression[2])
		if err != nil {
			fmt.Println(err)
			continue
		}
		result := opFunc(p1, p2)
		fmt.Println(result)
	}
}*/

/*func main() {
	f := func(j int) {
		fmt.Println("printing", j, "from inside of an anonymous function")
	}
	for i := 0; i < 5; i++ {
		f(i)
	}
}*/

/*func main() {
	for i := 0; i < 5; i++ {
		func(j int) {
			fmt.Println("printing", j, "from inside an anonymous function")
		}(i)
	}
}*/

/*var (
	add = func(i, j int) int {return i + j}
	sub = func(i, j int) int {return i - j}
	mul = func(i, j int) int {return i * j}
	div = func(i, j int) int {return i / j}
)

func main() {
	x := add(2, 3)
	fmt.Println(x)
	changeAdd()
	y := add(2, 3)
	fmt.Println(y)
}

func changeAdd() {
	add = func(i, j int) int {return i + j + j}
}*/

/*func main() {
	a := 20
	f := func() {
		fmt.Println(a)
		a := 30
		fmt.Println(a)
	}
	f()
	fmt.Println(a)
}*/

/*func add(i, j int) (int, error) {return i + j, nil}
func sub(i, j int) (int, error) {return i - j, nil}
func mul(i, j int) (int, error) {return i * j, nil}
func div(i, j int) (int, error) {
		if j == 0 {
			return j, errors.New("division by zero")
		}
		return i / j, nil
}
func mod(i, j int) (int, error) {return i % j, nil}

type opFuncType func(int, int) (int, error)

var opMap = map[string]opFuncType{
	"+": add,
	"-": sub,
	"*": mul,
	"/": div,
	"%": mod,
}

func main() {
	expressions := [][]string {
		{"2", "+", "3"},
	 	{"2", "-", "3"},
 		{"2", "*", "3"},
 		{"2", "/", "3"},
 		{"2", "%", "3"},
		{"two", "+", "three"},
 		{"5"},
		{"4", "/", "0"},
	}
	for _, expression := range expressions {
		if len(expression) != 3 {
			fmt.Println("invalid expression:", expression)
			continue
		}
		p1, err := strconv.Atoi(expression[0])
		if err != nil {
			fmt.Println(err)
			continue
		}
		op := expression[1]
		opFunc, ok := opMap[op]
		if !ok {
			fmt.Println("unsupported operation:", op)
			continue
		}
		p2, err := strconv.Atoi(expression[2])
		if err != nil {
			fmt.Println(err)
			continue
		}
		result, err := opFunc(p1, p2)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(result)
	}
}*/

/*func main() {
	a := 20
	f := func() {
		fmt.Println(a)
		a = 30
	}
	f()
	fmt.Println(a)
}*/

/*type Person struct {
	FirstName string
	LastName string
	Age int
}

func main() {
	people := []Person{
		{"Pat", "Patterson", 37},
		{"Tracy", "Bobdaughter", 23},
		{"Fred", "Fredson", 18},
	}
	fmt.Println(people)

	sort.Slice(people, func(i, j int) bool{
		return people[i].LastName < people[j].LastName
	})
	fmt.Println(people)

	sort.Slice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})
	fmt.Println(people)
}*/

/*func makeMult(base int) func(int) int {
	return func(factor int) int {
		return base * factor
	}
}

func main() {
	twoBase := makeMult(2)
	threeBase := makeMult(3)
	for i := 0; i < 3; i++ {
		fmt.Println(twoBase(i), threeBase(i))
	}
}*/

/*type MyFuncOpts struct {
	FirstName string
	LastName string
	Age int
}

func MyFunc(opts MyFuncOpts) error {

}

func main() {
	MyFunc(MyFuncOpts{
		LastName: "Patel",
		Age: 50,
	})
	MyFunc(MyFuncOpts{
		FirstName: "Joe",
		LastName: "Smith",
	})
}*/