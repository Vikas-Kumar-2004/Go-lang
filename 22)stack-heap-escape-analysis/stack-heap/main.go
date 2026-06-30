package main

import "fmt"

// Stack Example
func add() {
	x := 10
	y := 20

	fmt.Println("Sum:", x+y)
}

// Heap Example
func createUser() *string {
	name := "Vikas"

	// name escapes this function
	// so Go allocates it on the heap
	return &name
}

func main() {
	fmt.Println("=== Stack Example ===")
	add()

	fmt.Println("\n=== Heap Example ===")
	user := createUser()
	fmt.Println("User:", *user)
}

/*
Memory Flow
--------------------- 1. Stack Example When add() is called:------------------------------------------------------

add()
│
├── x = 10
├── y = 20
└── x + y = 30
Memory:
Stack
-----
x = 10
y = 20

After add() returns: 30
Stack
-----
(empty)

x and y are destroyed automatically.

--------------------- 2. Heap Example When createUser() is called:------------------------------------------------------

name := "Vikas"
return &name

Normally local variables live on the stack, but here we're returning the address of name.

If Go kept name on the stack:

createUser()
│
└── name = "Vikas"

After the function returns:

name destroyed ❌

Then the returned pointer would point to invalid memory.

To prevent this, Go's escape analysis moves name to the heap.

Memory:

Heap
----
name = "Vikas"

Stack
-----
user ---> Heap address

After createUser() returns:

Heap
----
name = "Vikas"  ✓ still exists

Stack
-----
user ---> Heap address

So:

fmt.Println(*user)

prints:

Vikas
Verify Using Escape Analysis

Save the file as main.go and run:

go build -gcflags="-m" main.go

You'll see something similar to:

moved to heap: name

This confirms that name was allocated on the heap.

Interview Answer
add():
x and y are local variables used only inside the function,
so they are allocated on the stack.

createUser():
name's address is returned from the function,
so the variable escapes the function scope and is
allocated on the heap by Go's escape analysis.

A useful rule:

Used only inside function  → Stack
Returned or shared outside → Heap
*/
