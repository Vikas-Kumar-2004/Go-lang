package main

import "fmt"

// type UserHandler struct {
//     userService service.UserService
// }

type Person struct {
	age int
}

// func NewUserHandler(userService service.UserService) *UserHandler {
//     return &UserHandler{
//         userService: userService,
//     }
// }

func NewPerson(age int) *Person {
	return &Person{
		age: age,
	}
}

// func (h *UserHandler) List(c *gin.Context) {
//     users, total, err := h.userService.List(c.Request.Context())
// }

func (p *Person) PrintAge() {
	fmt.Println("Age is:", p.age) // here p is lie this key word
}

func main() {

	// Like: h := handler.NewUserHandler(svc)
	p1 := NewPerson(25)

	// p1 →  points to  →  Person{age: 25}  (in memory)

	// p1 is not the data itself
	// p1 is the ADDRESS where the data lives

	// Internally becomes:
	// p1 := &Person{
	//     age: 25,
	// }

	p1.PrintAge()

	// Another way (direct struct creation)
	p2 := &Person{
		age: 30,
	}
	p2.PrintAge()

	// Then:
	// h := handler.NewUserHandler(svc)

	// Internally:
	// h := &UserHandler{
	//     userService: svc,
	// }

}

/*
---------------------------------------------------------------------------------------
// JAVA
class Person {
    private int age;

    // Constructor
    public Person(int age) {
        this.age = age;  // initialize
    }
}

// Usage
Person p = new Person(25);


// GO
type Person struct {
    age int
}

// Constructor
func NewPerson(age int) *Person {
    return &Person{
        age: age,  // same as this.age = age
    }
}

// Usage
p := NewPerson(25)

-------

// JAVA
Person p = new Person(25);
// p is an OBJECT

// GO
p := NewPerson(25)
// p is a POINTER TO STRUCT (*Person)

-- p := NewPerson(25)

p  →  points to  →  Person{age: 25}  (in memory)

p is not the data itself
p is the ADDRESS where the data lives


---Think of it Like This

// Java object
p = [ age: 25 ]         // p holds the data directly

// Go pointer
p = [ 0xc000018050 ]    // p holds memory ADDRESS
         │
         ▼
  [ age: 25 ]           // actual data lives here






































*/
