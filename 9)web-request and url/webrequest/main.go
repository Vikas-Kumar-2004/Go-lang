package main

import (
	"fmt"
	"io"
	"net/http"
	
)

const url="https://jsonplaceholder.typicode.com/posts"

func main() {

	fmt.Println("------------Web request----------")

	response,err:=http.Get(url)
	if err!=nil{
		panic(err)
	}


	fmt.Printf("Response if of type: %T \n",response)


	defer response.Body.Close()// our responsibility to close the connection


	databytes,err:=io.ReadAll(response.Body)
	if err!=nil{
		panic(err)
	}

	content:=string(databytes)
	fmt.Println("data  of Get Request :",content)


}