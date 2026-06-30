package main

import (
	"fmt"
	"sync"
)

func main() {

	fmt.Println("----------Channels in go routine------")

	

	myChannel := make(chan int,2)
	wg := &sync.WaitGroup{}



	wg.Add(2)

	go func(ch chan int, wg *sync.WaitGroup) {

		fmt.Println("Channel:", <-ch)


		wg.Done()
	}(myChannel, wg)

	go func(ch chan int, wg *sync.WaitGroup) {

		ch <- 5
		ch <-6

		close(ch)

		wg.Done()
	}(myChannel, wg)

	wg.Wait()

}
