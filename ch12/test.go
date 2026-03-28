package main

import (
//	"context"
	"fmt"
	"sync"
)

/*func process(val int) int {
	return val
}

func processConcurrenty(inVals []int) []int {
	// create that channels
	in := make(chan int, 5)
	out := make(chan int, 5)
	// launch processing goroutines
	for i := 0; i < 5; i++ {
		go func() {
			for val := range in {
				out <- process(val)
			}
		}()
	}
	// load the data into the in channel in another goroutine
	// read the data from the out channel
	// return the data
}*/
/*func main() {
	select {
	case v := <-ch:
		fmt.Println(v)
	case v := <-ch2:
		fmt.Println(v)
	case ch3 <- x:
		fmt.Println("wrote:", x)
	case <-ch4:
		fmt.Println("got value on ch4, but ignored it")
	}
}*/

/*func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		inGoroutine := 1
		ch1 <- inGoroutine
		fromMain := <-ch2
		fmt.Println("goroutine:", inGoroutine, fromMain)
	}()
	inMain := 2
	var fromGoroutine int
	select {
	case ch2 <- inMain:
	case fromGoroutine = <-ch1:
	}
	fmt.Println("main:", inMain, fromGoroutine)
}*/

/*func main() {
	a := []int{2, 4, 6, 8, 10}
	ch := make(chan int, len(a))
	for _, v := range a {
		go func() {
			ch <- v * 2
		}()
	}
	for i := 0; i < len(a); i++ {
		fmt.Println(<-ch)
	}
}

func countTo(max int) <- chan int {
	ch := make(chan int)
	go func() {
		for i :=0; i < max; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

func countTo(ctx context.Context, max int) <- chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < max; i++ {
			select {
			case <- ctx.Done():
				return
			case ch <- i:
			}
		}
	}()
	return ch
}

func main() {
	for i := range countTo(10) {
		fmt.Println(i)
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := countTo(ctx, 10)
	for i := range ch {
		if i > 5 {
			break
		}
		fmt.Println(i)
	}
}*/

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		doThing1()
	}()
	go func() {
		defer wg.Done()
		doThing2()
	}()
	go func() {
		defer wg.Done()
		doThing3()
	}()
	wg.Wait()
}

func doThing1() {
	fmt.Println("Thing 1 done!")
}

func doThing2() {
	fmt.Println("Thing 2 done!")
}

func doThing3() {
	fmt.Println("Thing 3 done!")
}
