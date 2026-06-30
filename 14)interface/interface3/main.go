package main

import "fmt"

// type UserService interface {
// 	List(ctx context.Context) ([]domain.User, int, error)
// }

/*--
Interface(contract) — it says "whoever claims to be a PersonService
must have a GetAge() method that returns int"  --- */

type PersonService interface {
	GetAge() int //interfaces can only have methods — never variables!
}

// type userService struct {
// 	repo repository.UserRepository
// }

type personService struct {
	age int //  Struct holds DATA only
}

// func NewUserService(
// 	repo repository.UserRepository,
// ) UserService {
// 	return &userService{
// 		repo: repo,
// 	}
// }

func NewPersonService(age int) PersonService {
	return &personService{ // // create the struct in memory (heap)

		age: age, // // inject the dependency
	}
}

// func (s *userService) List(
// 	ctx context.Context,
// ) ([]domain.User, int, error) {
// 	return s.repo.List(ctx)
// }

// Step 3 — THIS is how you fulfill the contract
//           Just write the method on the struct
// Go — IMPLICIT, no "implements" keyword
// Just having the method is enough
func (p *personService) GetAge() int {

	/**personService now automatically satisfies PersonService — no extra keyword needed.
	 */
	return p.age
}

func main() {
	// Create service ,like: svc := service.NewUserService(repo)
	ps := NewPersonService(25)

	// Use service
	fmt.Println(ps.GetAge())
}

/*
-----------------------

┌─────────────────────────────────────┐
         │           Your main/handler          │
         │                                      │
         │   ps := NewPersonService(25)         │
         │   ps.GetAge()  ← only sees this      │
         └──────────────┬──────────────────────┘
                        │ uses interface
         ┌──────────────▼──────────────────────┐
         │         PersonService interface      │
         │           GetAge() int               │
         └──────────────┬──────────────────────┘
                        │ implemented by
         ┌──────────────▼──────────────────────┐
         │         *personService struct        │
         │           age: 25                    │
         │           GetAge() → return p.age    │
         └─────────────────────────────────────┘

// Step 1 — Define the interface (contract)
interface PersonService {
    int getAge();  // must implement this
}

// Step 2 — Class EXPLICITLY says "implements PersonService"
class PersonServiceImpl implements PersonService {
    private int age;

    // Constructor
    public PersonServiceImpl(int age) {
        this.age = age;
    }

    // Step 3 — Fulfill the contract
    @Override
    public int getAge() {
        return age;
    }
}

// Step 4 — Use it
public class Main {
    public static void main(String[] args) {
        PersonService ps = new PersonServiceImpl(25);
        System.out.println(ps.getAge()); // 25
    }
}

-------------------------------------------

// Step 1 — Define the interface (contract)
type PersonService interface {
    GetAge() int  // must implement this
}

// Step 2 — Struct, NO "implements" keyword needed
type personService struct {
    age int
}

// Step 3 — Fulfill the contract just by writing the method
func (p *personService) GetAge() int {
    return p.age
}

// Step 4 — Use it
func main() {
    ps := NewPersonService(25)
    fmt.Println(ps.GetAge()) // 25
}




















*/
