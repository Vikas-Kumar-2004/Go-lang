package main

import "fmt"

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func main() {

	fmt.Println("-----------Structs-----------")
	// no inheritance,no super or parent,

	user1:=User{"vikas","vk541636@gmail.com",true,23}

	fmt.Println("User:",user1)
	fmt.Println("Age:",user1.Age)

	fmt.Printf("User details are:%+v \n",user1)
	fmt.Printf("Name is: %v and email is:%v ",user1.Name,user1.Email)


}
