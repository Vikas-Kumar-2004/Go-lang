package main

import "fmt"

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

// methods
func (u User) GetStatus() {
	fmt.Println("Is user Active:", u.Status)

}

func (u User) NewEmail() {
	u.Email = "test@.dev"
	fmt.Println("Email of this user is :", u.Email)
}
func main() {

	user1 := User{"vikas", "vk541636@gmail.com", true, 23}

	fmt.Println("User:", user1)
	fmt.Println("Age:", user1.Age)

	fmt.Printf("User details are:%+v \n", user1)
	fmt.Printf("Name is: %v and email is:%v \n", user1.Name, user1.Email)

	fmt.Println("-----------Methods--------------------")
	user1.GetStatus()

	user1.NewEmail()

	// cheking the original email is changed or not
	fmt.Printf("Name is: %v and email is:%v \n", user1.Name, user1.Email)

}
