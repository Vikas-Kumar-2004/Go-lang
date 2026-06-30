package main

import "fmt"



func myDefer(){
	// defer statemtnt push into stack  and work on LIFO
	for i:=0;i<5;i++{
		defer fmt.Println(i)
	}
}

func main() {

	fmt.Println("-----------Defer in go------")

	defer fmt.Println("world")// delay execution of function
	defer fmt.Println("One")

	defer fmt.Println("Two")// 
	defer fmt.Println("THree")//'

	fmt.Println("Hello")



	fmt.Println("-----------Defer  functions------")

	myDefer()







}