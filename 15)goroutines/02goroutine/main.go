package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func task(name string, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 1; i <= 3; i++ {

		fmt.Println(name, i)
		time.Sleep(time.Second)
	}
}

func main() {

	wg.Add(2)
	go task("A", &wg)
	go task("B", &wg)

	wg.Wait()

	// time.Sleep(time.Second * 3)
}
