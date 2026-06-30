package main

import "fmt"

func main() {

	fmt.Println("-------------Functions----------")
	greeter()

	result := adder(3, 5)
	fmt.Println("Result is :", result)


	 proRes:=proAdder(2,5,6,8)
	 fmt.Println("Pro result is :",proRes)
}

func proAdder(values...int) int {
	total:=0
	for _, val:=range values{
		total+=val
	}
	return  total
}

func adder(val1 int, val2 int) int  {
	return val1 + val2
}

func greeter() {
	fmt.Println("Hello ,Namaste from golang")
}
