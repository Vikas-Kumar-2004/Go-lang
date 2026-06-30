package main

import (
	"fmt"
	"sync"
	"time"
)


func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done() 


	for job := range jobs { 
		fmt.Println("Worker", id, "processing order", job)

		time.Sleep(time.Second)

	}
}

func main() {

	jobs := make(chan int)

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {

		wg.Add(1)

		go worker(i, jobs, &wg)

	}

	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	wg.Wait()

	fmt.Println("All orders completed")
}

/*1. Orders come → channel (queue)
2. 3 chefs start → goroutines
3. chefs wait at counter
4. orders placed in queue
5. chefs pick orders automatically
6. each chef processes order
7. no more orders → channel closed
8. wait until all chefs finish (WaitGroup)
9. program ends
*/
