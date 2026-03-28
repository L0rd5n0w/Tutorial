package main

import (
	"fmt"
	"io"
)

type MyInt int

func main() {
	var i any
	var mine MyInt = 20
	i = mine
	i2, ok := i.(int)
	if !ok {
		fmt.Errorf("unexpected type for %v:", i)
	}
	fmt.Println(i2)
	doThings(2)

//	i2 := i.(string)
//	fmt.Println(i2)
}

func doThings(i any) any {
	var k int = 1
	switch j := i.(type) {
	case nil:
		// is is nil, type of j is any
		return nil
	case int:
		//j is of type int
		fmt.Printf("%T, %v:", j, j)
	case MyInt:
		// j is of type MyInt
		fmt.Printf("%T", j)
	case io.Reader:
		//j is of io.Reader
		fmt.Printf("%T", j)
	case string:
		//j is of type string
		fmt.Printf("%T", j)
	case bool, rune:
		fmt.Printf("%T", j)
		// i is either a bool or rune, so j is of type any
	default:
		fmt.Printf("%T", j)
		//no idea what i is, so j is of type any
	}
	return k
}