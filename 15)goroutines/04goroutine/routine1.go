package main

import (
	"fmt"
	// "time"
)

func greeter(s string) {
	for i := 0; i < 4; i++ {
		// time.Sleep(time.Second) // wait so goroutine can run

		fmt.Println(s)
	}

}

func routineOneGo() {
	fmt.Println("------------Go routine 1----------")
	
	go greeter("Hello ")

	greeter("world")

}