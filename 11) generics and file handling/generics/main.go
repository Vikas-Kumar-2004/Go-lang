package main

import "fmt"

func PrintSlice(items []int) {

	for _, item := range items {
		fmt.Println("items:", item)
	}
}

func PrintAnything[T any](items []T) {
	for _, item := range items {
		fmt.Println("items:", item)
	}

}

func PrintStringSlice(items []string) {

	for _, item := range items {
		fmt.Println("items:", item)
	}
}

func Add[T int | float64](a T, b T) {
	println("Add:", a+b)

}

type stack struct {
	elements []int
}

type Queue[T any] struct {
	elements []T
}

func main() {

	nums := []int{1, 2, 3}
	PrintSlice(nums)

	names := []string{"golang", "typescript"}

	// PrintSlice(names);// we cannot pass string here ,we have topass integer here

	// then we have to make new function
	PrintStringSlice(names)

	// now we use generic
	fmt.Println("------------Generic--------")

	PrintAnything(nums)
	PrintAnything(names)
	fmt.Println("------------Generic of int and float --------")

	Add(2, 2.5)
	fmt.Println("------------Generic with struct  --------")
	myStack := stack{
		elements: []int{1, 2, 3},
	}

	// myStack := stack{
	// 	elements: []string{'A', 'B', 'C'},
	// } cannot use that because it is string type

	fmt.Println(myStack)

	myQueue := Queue[int]{
		elements: []int{1, 2, 3},
	}
	fmt.Println("Integer Queue:", myQueue)

	myQueue1 := Queue[string]{
		elements: []string{"A", "B", "C"},
	}
	fmt.Println("String  Queue:", myQueue1)

}
