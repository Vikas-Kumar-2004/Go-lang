package main

import "fmt"

func main() {

	fmt.Println("--------------map-------------")

	languages := make(map[string]string)
	// adding

	languages["js"] = "JavaScript"
	languages["rb"] = "Ruby"
	languages["py"] = "Python"
	languages["cpp"] = "C++"

	fmt.Println("List of Languages:", languages)
	fmt.Println("Js short for:", languages["js"])

	// delete values
	delete(languages, "rb")
	fmt.Println("List of Languages:", languages)

	fmt.Println("------------Loop are intersting in golang---------")
	for key, value := range languages {
		fmt.Printf("For Key %v, value is %v\n", key, value)
	}
}
