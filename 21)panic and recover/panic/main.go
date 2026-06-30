package main

import "fmt"

/* A panic is a runtime error that immediately stops the normal execution of a function

When a panic occurs:
Current function stops.
Deferred functions (defer) execute.
Program crashes if panic is not recovered.
*/
func main() {
	fmt.Println("Start")

	panic("something went wrong")

	fmt.Println("End") // Never executes
}