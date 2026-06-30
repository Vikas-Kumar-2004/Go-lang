package main

import "fmt"

func routineTwoGo() {
	fmt.Println("------------Go routine 2----------")

	websitelist := []string{
		"https://lco.dev",
		"https://go.dev",
		"https://google.com",
		"https://fb.com",
		"https://github.com",
	}

	for _, web := range websitelist {
		// go getStatusCode(web)// does not response

		go getStatusCode(web)
		wg.Add(1)

	}

	wg.Wait()
	fmt.Println("signals:", signals)

}
