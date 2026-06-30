package main

import (
	
	"math/rand"
	"fmt"
	"time"
)


func processNum(numChan chan int){
	for num:=range numChan{
   fmt.Println("Processing number channel:",num)

   time.Sleep(time.Second)


	}
}

func main() {

	fmt.Println("-------GO channels--------")

	numChan:=make(chan int)
	

	go processNum(numChan)
	 
	for{ // we dont need sleep ,bcoz it is infinite loo[]
		numChan <- rand.Intn(100)
	}

}