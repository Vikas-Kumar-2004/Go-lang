package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/trace"
	"time"
)

func worker(id int) {
	trace.WithRegion(context.Background(), fmt.Sprintf("worker-%d", id), func() {
		fmt.Printf("[Goroutine %d] started\n", id)

		for i := 1; i <= 3; i++ {
			fmt.Printf("[Goroutine %d] working iteration %d\n", id, i)
			time.Sleep(100 * time.Millisecond)
		}

		fmt.Printf("[Goroutine %d] finished\n", id)
	})
}

func main() {
	runtime.GOMAXPROCS(2)

	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	fmt.Println("Starting trace...")

	if err := trace.Start(f); err != nil {
		panic(err)
	}
	defer trace.Stop()

	trace.WithRegion(context.Background(), "main", func() {
		fmt.Println("[main goroutine] started")

		for i := 1; i <= 5; i++ {
			go worker(i)
		}

		for i := 1; i <= 3; i++ {
			fmt.Printf("[main goroutine] working iteration %d\n", i)
			time.Sleep(200 * time.Millisecond)
		}

		fmt.Println("[main goroutine] finished")
	})

	// give goroutines time to finish
	time.Sleep(2 * time.Second)
}