package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("----------------Slices in Go----------------------")

	var fruitList=[]string{"Apple","Tomato","Peach"}

	fmt.Printf("Type of this fruitList is :%T,\n",fruitList)
    
	// add data in  fruitList
	fruitList = append(fruitList, "mango","Banana","Grapes","PineApple")
	fmt.Println("Fruit List:",fruitList)

	// add data in  fruitList
    fruitList=append(fruitList[1:])
	fmt.Println("Fruit List:",fruitList)

	//
	fruitList = append(fruitList[1:3])
	fmt.Println("Fruit List:",fruitList)

	//
	fruitList = append(fruitList[:3])// print from 0th idx to 2nd idx
	fmt.Println("Fruit List:",fruitList)

	fmt.Println("-----------make keyword----------")

	highScore:=make([]int,4)
	highScore[0]=234
	highScore[1]=190
	highScore[2]=345
	highScore[3]=867

	fmt.Println("HighScores: ",highScore)
	// highScore[4]=734 // not possible because of out of bound index
	
	highScore = append(highScore, 395,900)// append possible
	fmt.Println("HighScores: ",highScore)

	fmt.Println("-----------sort----------")
	sort.Ints(highScore)
	fmt.Println("HighScores: ",highScore)

	fmt.Println("-----------Bool Value----------")

	fmt.Println(sort.IntsAreSorted(highScore))

	fmt.Println("-----------REmove value  from slice based on index----------")
    
	var courses=[]string{"reactjs","javascript","swift","python"}

	fmt.Println("courses:",courses)

	var idx int=2
	courses = append(courses[:idx],courses[idx+1:]...)
	fmt.Println("courses:",courses)

 








	










}