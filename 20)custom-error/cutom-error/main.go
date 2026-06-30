package main

import (
	"errors"
	"fmt"
	"os"
)

// Go allows creating your own errors ie Creating Custom Errors
func sum(a, b int) (result int, err error) {
	if a <= 0 || b <= 0 {
		return 0, errors.New("values can't be zero or less than 1")
		// 		👉 NOT using err variable ,You are directly returning values:
		// 0 → result and errors.New(...) → error

		// So this line means: return result, err ,because But you are giving values directly
	}
	return a + b, nil
}

func main() {
	// fmt.Println("-------------------------custom error----------------------")
	// c, err := sum(10, -2)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }
	// fmt.Println("value of c:", c)
	
	fmt.Println("------------------- System Generated Error -------------------")
// to check system error ,commnt the aboce code first
	file, err := os.Open("./data.txt")
	if err != nil {
		fmt.Println("Error:", err)
		fmt.Println("Error:", err.Error()) // same as above // inbuitl errr 

		return
	}

	fmt.Println("file:", file)

	defer file.Close()

}
