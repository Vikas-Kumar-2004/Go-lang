package main

import (
	"fmt"
	"net/url"
)
var myurl string ="https://api.randomsite.com:443/v1/users/profile?id=42&active=true"


func main() {

	fmt.Println("--------Handling url in golang----------")
	fmt.Println("url:",myurl)

	// parsing  , we have url library 

	result,_:=url.Parse(myurl)

	fmt.Println("Scheme: ",result.Scheme)
	fmt.Println("Host: ",result.Host)
	fmt.Println("Path: ",result.Path)
	fmt.Println("Port: ",result.Port())
	fmt.Println("RawQuery: ",result.RawQuery)

	qparams:=result.Query()
	fmt.Printf("The type of query params are : %T\n",qparams)


}