package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string `json:name`
	Age  int    `json:age`
}

func main() {
	fmt.Println("--------------Normal Reflection--------")
	name := "vikas"
	t := reflect.TypeOf(name)
	v := reflect.ValueOf(name)
	fmt.Println("Type:", t)
	fmt.Println("Value:", v)
	fmt.Println("Kind:", t.Kind())

	fmt.Println("--------------Reflection with struct --------")
	u := User{
		Name: "Pranshu",
		Age:  23,
	}

	t1 := reflect.TypeOf(u)
	v1 := reflect.ValueOf(u)

	fmt.Println("Struct name:", t1.Name())

	for i := 0; i < t1.NumField(); i++ {
		field := t1.Field(i)
		value := v1.Field(i)

		fmt.Println("Field name:", field.Name)
		fmt.Println("Field value:", value)
	}
}
