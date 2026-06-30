package main

import (
	"fmt"
	"time"
)

func emailSender(emailChan chan string, done chan bool) {

	defer func() { done <- true }()

	for email := range emailChan {
		fmt.Println("Sending email to:", email)
		time.Sleep(time.Second)
	}
}

func main() {
	fmt.Println("--------Go channels---------")
	emailChan := make(chan string, 10) // bufferd channel-- non blocking
	// store data like queue

	done := make(chan bool) // for synchronization

	go emailSender(emailChan, done)

	for i := 0; i < 10; i++ {
		emailChan <- fmt.Sprintf("%d @gmail.com", i)
	}

	close(emailChan) // varna deadlock aaega  for bufferd channels

	fmt.Println("--Done sending--")

	<-done
}
