package main

import (
	//"bytes"
	//"error"
	"fmt"
	//"os"
)

/*func fileLen(string) (int, error) {
	fn := os.Args[1]
	b := make([]byte, 2048)
	
	f, err := os.Open(fn)
	if err != nil {
		fmt.Println(err)
	}
	defer f.Close()

	//for {
		count, err := f.Read(b)
		os.Stdout.Write(b[:count])
		if err != nil {
			fmt.Println(err)
		}
		break
		return count, nil
	//}
	count, err := f.Read(b)
	os.Stdout.Write(b[:count])
	if err != nil {
		fmt.Println(err)
	}
	return count, nil
}*/

func prefixer(base string) func(string) string {
	return func(factor string) string {return base + " " + factor}
}

func main() {
	helloPrefix := prefixer("Hello")
	fmt.Println(helloPrefix("Bob"))
	fmt.Println(helloPrefix("Maria"))
}