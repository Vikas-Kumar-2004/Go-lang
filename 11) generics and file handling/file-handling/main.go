package main

import (
	"fmt"
	"io"
	"os"
)

func readFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	fmt.Println("Data in file:", string(data))
}

func main() {
	fmt.Println("-------------files in Go-------------")

	content := "This need to go in a file - LearnCodeOnline.in"

	file, err := os.Create("./data.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}

	fmt.Println("Length is:", length)

	readFile("./data.txt")
}