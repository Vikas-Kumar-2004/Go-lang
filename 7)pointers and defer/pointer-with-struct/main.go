package main

import "fmt"

type User struct {
	Name string
}

func changeName(u *User) {
	u.Name = "Rahul"
}

func main() {
	user := User{Name: "Vikas"}

	changeName(&user)

	fmt.Println(user.Name)
}

/*

Without Pointer: The whole struct is copied.
With Pointer: No copy is made; the original struct is modified.


*/