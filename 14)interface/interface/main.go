package main

import "fmt"

// 1. Define an interface
type Animal interface {
    Sound() string
    Name() string
}

// 2. Define types
type Dog struct{}
type Cat struct{}

// 3. Implement the interface (implicitly)
func (d Dog) Sound() string { return "Woof!" }
func (d Dog) Name() string  { return "Dog" }

func (c Cat) Sound() string { return "Meow!" }
func (c Cat) Name() string  { return "Cat" }

// 4. Function that accepts the interface
func Describe(a Animal) {
    fmt.Printf("%s says %s\n", a.Name(), a.Sound())
}

func main() {
    dog := Dog{}
    cat := Cat{}

    Describe(dog) // Dog says Woof!
    Describe(cat) // Cat says Meow!
}