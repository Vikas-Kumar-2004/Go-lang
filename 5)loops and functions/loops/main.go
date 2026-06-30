package main

import "fmt"

func main() {
	fmt.Println("----------Loops-----------")

	days := []string{"sun", "Tue", "wed", "fri", "sat"}
	fmt.Println("Days:", days)

	fmt.Println("----------1st method-----------")

	for i := 0; i < len(days); i++ { // no ++i
		fmt.Println(days[i])

	}

	fmt.Println("----------2nd method-----------")
	for x := range days {
		fmt.Println(days[x])
	}

	fmt.Println("----------3rd method-----------")

	for idx, day := range days {
		fmt.Printf("index is %v and value is %v \n", idx, day)
	}

	fmt.Println("------------Break keyword--------")

	rogueValue := 1
	// similiar to while loop
	for rogueValue < 10 {

		if rogueValue == 5 {
			break
		}
		fmt.Println("Value is :", rogueValue)
		rogueValue++
	}

	fmt.Println("------------Continue  keyword--------")
	a := 1
	// similiar to while loop
	for a < 10 {

		// if(a==2){
		// 	goto lco
		// }

		if a == 5 {
			a++
			continue
		}
		fmt.Println("Value is :", a)
		a++
	}
	fmt.Println("------------GOto  keyword--------")

	// lco: // lco is label name
	fmt.Println("Jumping at the given label")


}
