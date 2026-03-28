package main

import (
//	"fmt"
//	"time"
)

/*type Counter struct {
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


type Stringer interface {
	String() string
}

type Incrementer interface {
	Increment()
}


func main() {
	var myStringer fmt.Stringer
	var myIncrementer Incrementer
	pointerCounter := &Counter{}
	valueCounter := Counter{}

	myStringer = pointerCounter
	myStringer = valueCounter

	myIncrementer = pointerCounter
	myIncrementer = valueCounter

	fmt.Println(myStringer, myIncrementer)
}*/

/*type LogicProvider struct {}

func (lp LogicProvider) Process(data string) string {
	//business logic
	return data
}

type Logic interface {
	Process(data string) string
}

type Client struct {
	L Logic
}

func (c Client) Program() {
	c.L.Process(data)
}

func main() {
	c := Client{
		L : LogicProvider{}, 
	}
	c.Program()
}*/