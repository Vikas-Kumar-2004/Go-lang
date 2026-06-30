package main

import "fmt"

func square(x int) int {
	return x * x
}

func giveMyNumber() *int {
	number := 100
	return &number
}

func main() {
	n := square(5)
	fmt.Println("Square of stack variable:", n)

	number := giveMyNumber()
	fmt.Println("Number of heap variable:", *number)
}

/*
createUser scope
+-----------+
|   name    |
+-----------+

     |
     | escape
     v

outside function

Important Interview Point

--------Stack

Fast
Automatic cleanup
Function return hote hi memory free

---------Heap

Slower
GC cleanup karta hai
Data function return ke baad bhi survive kar sakta hai

Rule:

Used only inside function  -> Stack

Needed after function ends -> Heap

Aur moved to heap: name ka actual matlab:

Compiler ne decide kiya:
"name stack par nahi,
heap par allocate hoga."

Na ki runtime mein stack se heap mein copy hua hai. Ye compiler ka allocation decision hai.
*/
