package main

import (
	"fmt"
	"time"
)


func task(name string) {
    for i := 1; i <= 3; i++ {
        fmt.Println(name, i)
        time.Sleep(time.Millisecond * 500)
    }
}

func main() {

	fmt.Println("-----------------Go orutine 1---------")
	task("A")
    task("B")

}