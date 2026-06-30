package main

import "fmt"
// Even if a panic occurs, deferred functions still run.

func main() {
	defer fmt.Println("Deferred function executed")

	fmt.Println("Start")

	panic("unexpected error")
}