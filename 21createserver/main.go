package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func PerformPostFormRequest() {
	const myurl = "http://localhost:3000/postform"

	// form-data

	data := url.Values{}
	data.Add("Firstname", "vikas")
	data.Add("lastname", "kumar")
	data.Add("email", "vk541636@gmail.com")

	response, err := http.PostForm(myurl, data)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	
	content,_:=io.ReadAll(response.Body)
	fmt.Println("Content:",string(content))

}

func PerformPostJsonRequest() {
	const myurl = "http://localhost:3000/post"

	// fake json payload

	requestBody := strings.NewReader(`
{
  "coursename": "Let's go with golang",
  "price": 0,
  "platform": "vs code online"
}

`)

	response, err := http.Post(myurl, "application/json", requestBody)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)

	fmt.Println("Content:", string(content))

}

// 1st type of declaration GET request
func PerformGetRequest() {
	const myurl = "http://localhost:3000/get"

	response, err := http.Get(myurl)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close() // its our duty

	fmt.Println("Status code:", response.StatusCode)
	fmt.Println("Content Length is:", response.ContentLength)

	content, _ := io.ReadAll(response.Body)

	// content is in byteformat
	fmt.Println("Content :", string(content))
}

// 2nd type of declaration GET request

func PerformGetRequest2() {
	const myurl = "http://localhost:3000/get"

	response, err := http.Get(myurl)

	if err != nil {
		panic(err)
	}

	defer response.Body.Close() // its our duty

	fmt.Println("Status code:", response.StatusCode)
	fmt.Println("Content Length is:", response.ContentLength)

	var responseString strings.Builder

	content, _ := io.ReadAll(response.Body)

	byteCount, _ := responseString.Write(content)

	fmt.Println("byte Count :", byteCount)

	fmt.Println("Content:", responseString.String())

}

func main() {
	fmt.Println("----------Welcome to web verb video------------")

	// PerformGetRequest()
	// PerformGetRequest2()
	// PerformPostJsonRequest()
	PerformPostFormRequest()

}
