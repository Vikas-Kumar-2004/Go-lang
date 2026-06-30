package main

import (
	"fmt"
	"time"
)

func main(){
	fmt.Println("hello")
	presentTime:=time.Now();
	fmt.Println("------------Time Format-------------------")

	fmt.Println("Time:",presentTime)

	fmt.Println("Time:",presentTime.Format("01-02-2006")) // mandatory time
	fmt.Println("Time:",presentTime.Format("01-02-2006 Monday")) // mandatory time
	fmt.Println("Time:",presentTime.Format("01-02-2006 15:04:05 Monday")) // mandatory time

	fmt.Println("------------Date Format-------------------")

	createdDate:=time.Date(2020,time.September,10,22,24,0,0,time.UTC)
	fmt.Println("Date:",createdDate)

	fmt.Println("Date:",createdDate.Format("01-02-2006 Monday"))



	


}