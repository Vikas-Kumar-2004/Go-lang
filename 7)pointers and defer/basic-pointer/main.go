package main

import "fmt"

func main() {

	fmt.Println("------------Pointers-------------")

	var myPtr *int 
	fmt.Println("Value of pointer is:",myPtr)

	myNumber:=23
	var ptr  = &myNumber
	fmt.Println("Value of MyNumber pointer  is:",ptr)
	fmt.Println("Value of MyNumber pointer value  is:",*ptr)

	*ptr=*ptr *2
	fmt.Println("New Value is:",*ptr)







}