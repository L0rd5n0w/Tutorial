package main

import (
	"fmt"
	"time"
)

/*type Person struct {
	FirstName string
	LastName string
	Age int
}

func (p Person) String() string {
	return fmt. Sprintf("%s %s, age %d", p.FirstName, p.LastName, p.Age)
}

func main() {
	p := Person {
		FirstName: "Fred",
		LastName: "Fredson",
		Age: 52,
	}

	output := p.String()
	fmt.Println(output)
}

type Counter struct {
	total int
	lastUpdated time.Time
}




func main() {
	var c Counter
	fmt.Println(c.String())
	c.Increment()
	c.Increment()
	fmt.Println(c.String())

	c := &Counter{}
	fmt.Println(c.String())
	c.Increment()
	fmt.Println(c.String())
}*/

type Counter struct {
	total int
	lastUpdated time.Time
}

func (c Counter) String() string {
	return fmt.Sprintf("total: %d, last updated: %v", c.total, c.lastUpdated)
}

func (c *Counter) Increment() {
	c.total++
	c.lastUpdated = time.Now()
}

/*func doUpdateWrong(c Counter) {
	c.Increment()
	fmt.Println("in doUpdateWrong:", c.String())
}

func doUpdateRight(c *Counter) {
	c.Increment()
	fmt.Println("in doUpdateRight:", c.String())
}

func main() {
	var c Counter
	doUpdateWrong(c)
	fmt.Println("in main", c.String())
	doUpdateRight(&c)
	fmt.Println("in main:", c.String())
}*/

/*type IntTree struct {
	val int
	left, right *IntTree
}

func (it *IntTree) Insert(val int) *IntTree {
	if it == nil {
		return &IntTree{val: val}
	}
	if val < it.val {
		it.left = it.left.Insert(val)
	} else if val > it.val {
		it.right = it.right.Insert(val)
	}
	return it
}

func (it *IntTree) Contains(val int) bool {
	switch {
	case it == nil:
		return false
	case val < it.val:
		return it.left.Contains(val)
	case val > it.val:
		return it.right.Contains(val)
	default:
		return true
	}
}

func main() {
	var it *IntTree
	it = it.Insert(5)
	it = it.Insert(3)
	it = it.Insert(10)
	it = it.Insert(2)
	fmt.Println(it.Contains(2))
	fmt.Println(it.Contains(12))
}*/

/*type Adder struct {
	start int
}

func (a Adder) AddTo(val int) int {
	return a.start + val
}

func main() {
	myAdder := Adder{start: 10}
	fmt.Println(myAdder.AddTo(5))

	f1 := myAdder.AddTo
	fmt.Println(f1(10))

	f2 := Adder.AddTo
	fmt.Println(f2(myAdder, 15))
}*/

/*type MailCategory int

const (
	Uncategorized MailCategory = iota
	Personal
	Spam
	SOcila
	Advertisement
)*/

/*type Employee struct {
	Name string
	ID string
}

func (e Employee) Description() string {
	return fmt.Sprintf("%s (%s)", e.Name, e.ID)
}

type Manager struct {
	Employee
	Reports []Employee
}

func (m Manager) FindNewEMployee() []Employee {
	//do business logic
}

func main() {
	m := Manager{
		Employee: Employee{
			Name: "Bob bobson",
			ID: "12345",
		},
		Reports: []Employee{},
	}
	fmt.Println(m.ID)
	fmt.Println(m.Description())
}*/

/*type Inner struct {
	x int
}

type Outer struct {
	Inner
	x int
}

func main() {
	o := Outer {
		Inner: Inner{
			x: 10,
		},
		x: 20,
	}
	fmt.Println(o.x)
	fmt.Println(o.Inner.x)
}*/

/*type Inner struct {
	A int
}

func (I Inner) IntPrinter(val int) string {
	return fmt.Sprintf("Inner: %d", val)
}

func (i Inner) Double() string {
	return i.IntPrinter(i.A * 2)
}

type Outer struct {
	Inner
	s string
}

func (o Outer) IntPrinter(val int) string {
	return fmt.Sprintf("Outer: %d", val)
}

func main() {
	o := Outer{
		Inner: Inner{
			A: 10,
		},
		s: "Hello",
	}
	fmt.Println(o.Double())
}*/

