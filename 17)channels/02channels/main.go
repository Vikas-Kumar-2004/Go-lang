package main

import (
	"fmt"
	"time"
)


func processNum(numChan chan int){
   fmt.Println("Processing number channel:",<-numChan)
}

func main() {

	fmt.Println("-------GO channels--------")

	numChan:=make(chan int)
	// numChan<-5 not work 

	go processNum(numChan)
	 
	numChan<-5

	time.Sleep(time.Second*2)
}