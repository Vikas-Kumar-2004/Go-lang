package main

import (
	"fmt"
)

type MyError struct {
	Message string
}

func (e *MyError) Error() string {
	return e.Message
}

// Sentinel Error
var ErrUnderAge = &MyError{
	Message: "age must be 18 or above",
}

func checkAge(age int) error {
	if age < 18 {
		return ErrUnderAge
	}
	return nil
}

func main() {
	fmt.Println("---------------- Sential  Error ----------------")

	err := checkAge(12)

	if err == ErrUnderAge {
		fmt.Println("Sentinel Error:", err)
	}
}