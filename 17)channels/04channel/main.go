package main

import (
	"fmt"
	"time"
)

func task(name string, done chan bool) {
	for i := 1; i <= 3; i++ {
		fmt.Println(name, i)
		time.Sleep(time.Millisecond * 500)
	}

	done <- true // signal: task finished
}

func main() {
	done := make(chan bool)

	go task("A", done)
	go task("B", done)

	// wait for both go routine
	<-done
	<-done
}
