package main

import "fmt"

func main() {
	fmt.Println("--------Channels------")
	messaagechan:=make(chan string) // unbuffered channel

	messaagechan <-"ping value" //You are trying to send data

	// For unbuffered channel: Send must wait for receiver
	
	// Program says: “Wait, I need someone to receive this”
    // Receiver is not started yet
	msg:=<-messaagechan //It never reaches there , Because it is already stuck above
	fmt.Println("Message:",msg) //then deadlock happend

}