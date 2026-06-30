package main

import "fmt"

func update(n int) { // pass by reference : n *int
	n = 100 //  *n=100
}

func main() {
	x := 10
	update(x) // update(&x)

	fmt.Println(x)
}
