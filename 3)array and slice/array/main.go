package main

import "fmt"

func main() {
	fmt.Println("--------------Array ---------------")
	var fruitList [4] string
	
	fruitList[0]="Apple"
	fruitList[1]="Tomato"
	fruitList[3]="Peach"

	fmt.Println("FruitList is :",fruitList)
	fmt.Println("Length of FruitList :",len(fruitList))

	var vegList= [3] string{"potato","beans","mushroom"}
	fmt.Println("Vegy List is:",vegList)


}