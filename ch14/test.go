package main

import (
	"math/rand"
	"fmt"
	"time"
)

func main() {
	start := time.Now()
for {
	x := rand.Intn(100)
	if x == 99 {
		fmt.Println(x)
		break
		}
	}
	stop := time.Since(start)
		fmt.Println(stop)
}