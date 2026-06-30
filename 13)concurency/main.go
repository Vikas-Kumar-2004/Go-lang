package main

import (
	"fmt"
	"sync"
	"time"
)

/*🍔 Real Story: Food Order System (mapped to Go)

Imagine this system:

Customers place orders 🍔
Orders go into a counter (queue)
3 chefs are working 👨‍🍳👨‍🍳👨‍🍳
Each chef picks next available order

Now map it to your code.
*/
// Create worker function (chef logic) 👉 This is your “chef”
func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done() // “When this worker finishes, inform manager”

	// 🍽️ Step 4: First chef picks first order : Chef 1 → takes Order 1

	for job := range jobs { // 👉 Means: “Keep taking next available order”
		fmt.Println("Worker", id, "processing order", job)
		/*🔥 Step 5: Other chefs also pick orders

		  Because 3 chefs are running in parallel:

		  Chef 2 → Order 2
		  Chef 3 → Order 3
		  Chef 1 → Order 4
		  Chef 2 → Order 5

		  👉 This is random but safe distribution

		  Go runtime decides who gets which job.
		*/

		// ⏳ Step 6: Each chef takes time (work simulation)
		time.Sleep(time.Second)

		/*		Means:
				Chef is cooking food for 1 second
				So real flow:
				Pick order → cook → finish → pick next */
	}
}

func main() {
	// 📡 Step 3: Channel = Order counter

	jobs := make(chan int) // // Isme jobs bheji jayengi Eg:  jobs <- 1, jobs <- 2, jobs <- 3.......

	var wg sync.WaitGroup // // Ye workers ko track karega.Matlab: kitne workers start hue ,kitne finish hue

	// — Workers Start Hue
	for i := 1; i <= 3; i++ {
		// Loop 3 baar chalega. First iteration i = 1 ,wg.Add(1) ,WaitGroup bolta: “1 worker abhi active hai.”
		// Fir: go worker(1, jobs, results, &wg) Ek goroutine start ho gayi. Worker 1 background mein run karne laga.

		wg.Add(1)
		// Second iteration :Worker 2 start hua. and Third iteration : Worker 3 start hua.
		//Ab: 3 goroutines ready hain ,sab jobs ka wait kar rahe hain

		go worker(i, jobs, &wg)

	}

	// 📦 Step 1: Order comes (jobs sent to channel) // send 5 jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	/*What happens here? Think: 🧑 Customer places order: Order 1, Order 2, Order 3 ,Order 4, Order 5

	  These orders go into a queue (channel): jobs channel = [1,2,3,4,5] */

	//   📉 Step 7: No more orders → channel closed
	close(jobs)
	/*		Means:

	🚫 “No new customers will come”

	So chefs now:

	finish remaining orders and stop waiting
	*/
	// wait for all workers to finish

	// ⏳ Step 8: WaitGroup = Manager watching chefs
	wg.Wait()
	/*Think:
	👨‍💼 Manager says:
	“I will not close shop until all chefs finish cooking”
	So:
	Main program waits
	Even if main tries to exit → it waits
	*/

	/*🏁 Step 9: Everything finished
	All chefs done cooking
	Shop closes*/

	fmt.Println("All orders completed")
}

/*1. Orders come → channel (queue)
2. 3 chefs start → goroutines
3. chefs wait at counter
4. orders placed in queue
5. chefs pick orders automatically
6. each chef processes order
7. no more orders → channel closed
8. wait until all chefs finish (WaitGroup)
9. program ends
*/
