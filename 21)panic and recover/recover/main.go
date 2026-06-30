package main

import "fmt"

// recover() is used to catch a panic and prevent the program from crashing.
// Important: recover() only works inside a deferred function.

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from:", r)
		}
	}()

	fmt.Println("Start")           // ✅ Executes
	panic("Something went wrong!") // ❌ Stops here
	fmt.Println("End")
}
