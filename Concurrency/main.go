package main

import (
	"fmt"
	"time"
)

func greet(phrase string, doneChan chan bool) {
	fmt.Println("Hello!", phrase)
}

func slowGreet(phrase string, doneChan chan bool) {
	time.Sleep(3 * time.Second) // simulate a slow, long-taking task
	fmt.Println("Hello!", phrase)
	if doneChan != nil {
		// publish true in doneChan
		doneChan <- true
	}
}

func main_who_does_not_wait() {
	greet("Nice to meet you!", nil)
	greet("How are you?", nil)
	//go - execute as a separate thread!
	go slowGreet("How ... are ... you ...?", nil)
	// this way program ends without waiting for slowGreet
	greet("I hope you're liking the course!", nil)
}

func main_that_waits_for_one_only() {
	// create a channel that will recieve a boolean value
	doneChan := make(chan bool)
	go greet("Nice to meet you!", doneChan)
	go greet("How are you?", doneChan)
	go slowGreet("How ... are ... you ...?", doneChan)
	go greet("I hope you're liking the course!", doneChan)
	// wait for a notification in the doneChan
	<-doneChan
	//for each time we use the coneChan, we need to wait - in this case we need to call this 4 times
	// not scalable
}

func main() {
	// create a channel that will receive all boolean values
	//donesChan := make([]chan bool, 4)
	// create another channel for each entry
	//donesChan[0] = make(chan bool)

	//go greet("Nice to meet you!", donesChan[0])
	//donesChan[1] = make(chan bool)
	//go greet("How are you?", donesChan[1])
	//donesChan[2] = make(chan bool)
	//go slowGreet("How ... are ... you ...?", donesChan[2])
	//donesChan[3] = make(chan bool)
	//go greet("I hope you're liking the course!", donesChan[3])
	// wait for all notifications in the donesChan

	//for _, done := range donesChan {
	//	<-done
	//}

	// OR
	donesChan := make(chan bool)

	go greet("Nice to meet you!", donesChan)
	go greet("How are you?", donesChan)
	go slowGreet("How ... are ... you ...?", donesChan)
	go greet("I hope you're liking the course!", donesChan)

	for done := range donesChan {
		// will keep waiting for new messages unless the channel is closed
		//close(donesChan)
	}
}
