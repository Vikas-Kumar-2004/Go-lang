package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("----------------Conversion in golang----------------------- ")
	fmt.Println("Welcome to our Pizza app")
	fmt.Print("Please rate our pizza between 1 and 5:")
	reader:=bufio.NewReader(os.Stdin)

	input,_:=reader.ReadString('\n')
	fmt.Println("Thanks for rating",input)// string type of input 
	// numRating=input+1// cannot do now 

	// numRatng, err:=strconv.ParseFloat(input,64) it shows '\n' at end whch makes it string .ie "5\r\n"
	// to convert it it number we do cut operations
	numRatng, err:=strconv.ParseFloat(strings.TrimSpace(input),64)
	

	if err!=nil{
		fmt.Println("Error:",err)
	}else{
		fmt.Println("Added 1 to your Rating :",numRatng+1)
	}

	





}