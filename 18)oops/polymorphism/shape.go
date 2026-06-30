package main

import "fmt"

// -- run time polymorphism
type Shape interface {
	Render()
}

type Circle struct{}

type Square struct{}

func (c Circle) Render() {
	fmt.Println("Circle is getting rendered")
}

func (s Square) Render() {
	fmt.Println("Square is getting rendered")
}

func main() {
	var s Shape

	s = Circle{}
	s.Render()

	s = Square{}
	s.Render()
}