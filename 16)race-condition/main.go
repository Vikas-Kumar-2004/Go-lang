package main

import (
	"fmt"
	"sync"
)



func main() {

	fmt.Println("-------------Race Condition------------")

   wg:=&sync.WaitGroup{}
   mutx:=&sync.Mutex{}


  var score=[]int {0}


    wg.Add(3)
	go func (wg *sync.WaitGroup,m *sync.Mutex){
		fmt.Println("1 go routinne")
		mutx.Lock()
		score = append(score, 1)
		mutx.Unlock()

		wg.Done()// its my responsibility to close wg
	}(wg,mutx)

    
   
	go func (wg *sync.WaitGroup,m *sync.Mutex){
		fmt.Println("2nd go routinne")

        mutx.Lock()
		score = append(score, 2)
		mutx.Unlock()

     wg.Done()

	}(wg,mutx)
	
	go func (wg *sync.WaitGroup,m *sync.Mutex){
		fmt.Println("3rd go routinne")
		mutx.Lock()
		score = append(score, 3)
		mutx.Unlock()

		wg.Done()

	}(wg,mutx)
	

	wg.Wait()

	fmt.Println("Score:",score)
}