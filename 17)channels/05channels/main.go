package main

import "fmt"

func main() {
	fmt.Println("--------Go channels---------")
	emailChan := make(chan string, 2) // bufferd channel-- non blocking
	// store data like queue

	emailChan <- "1@gmail.com"
	emailChan <- "2@gmail.com"
	// emailChan<-"3@gmail.com"  isko krte hi deadlock lgega

	fmt.Println("message:", <-emailChan)
	fmt.Println("message:", <-emailChan)
	// fmt.Println("message:",<-emailChan) // ab deadlock lagega

}
