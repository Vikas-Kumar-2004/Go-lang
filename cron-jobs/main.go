package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {

	c := cron.New(cron.WithSeconds()) 
	// New : Creates cron scheduler.

	c.AddFunc("* * * * * *", func() {
		fmt.Println("Function is running:", time.Now().Format("15:04:05"))
	})

	/*
		* * * * * *
		| | | | | |
		| | | | | └── day of week
		| | | | └──── month
		| | | └────── day
		| | └──────── hour
		| └────────── minute
		└──────────── second

	*/

	c.Start() // Starts the scheduler.

	select {} // Prevents program from exiting. Without it: main() finishes → program stops
}
