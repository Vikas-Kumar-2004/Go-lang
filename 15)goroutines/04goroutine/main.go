package main

import (
	"fmt"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var wg sync.WaitGroup // wg is wait group// thesea re pointer

var mutx sync.Mutex// we create pointer

func getStatusCode(endpoint string) {

	defer wg.Done()
	res, err := http.Get(endpoint)
	if err != nil {

		fmt.Println("OOPS in endpoint")
	} else {
        mutx.Lock()
		signals = append(signals, endpoint)
		mutx.Unlock()
		fmt.Printf("%d status code for the %s\n", res.StatusCode, endpoint)

	}

}

func main() {
	// routineOneGo()
	routineTwoGo()

}
