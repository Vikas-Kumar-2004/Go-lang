package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){

	fmt.Println("---- ---Welcome to user input------------ ")

	reader:=bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating for our pizza:")

	// Comma ok || err err
	input ,_:=reader.ReadString('\n')
	fmt.Println("Thanks for rating",input)
	fmt.Printf("Type of this rating is :%T,",input)

	

}