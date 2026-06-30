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

func checkAge(age int) error {
	if age < 18 {
		return &MyError{
			Message: "age must be 18 or above",
		}
	}
	return nil
}

func main() {
	fmt.Println("---------------- Custom Error ----------------")
	err := checkAge(12)

	if err != nil {
		fmt.Println("Custom Error:", err)
	}
}