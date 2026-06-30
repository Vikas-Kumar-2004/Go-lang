package main

import "fmt"

func main() {

	fmt.Println("-----------If else-------------")
	loginCount:=10
	var result string 

	if loginCount<10{
            result="regular user"
	}else if loginCount>10{
		result="watch out"
	}else{
		result="Exactly 10 login count"
	}

	fmt.Println("Result:",result)

	
	fmt.Println("-----------Even Odd-------------")
	num:=10
	if num%2==0{
		fmt.Println("Number is even")
	}else{
		fmt.Println("Number is odd")
	}

	// used in web handling request

	if num:=3 ;num<10{
		fmt.Println("Num is less than 10")
	}else{
		fmt.Println("Num is not less than 10 ")
	}

}