package main

import (
	"fmt"
	"time"
)

func greet(phrase string) {
	fmt.Println("Hello!", phrase)
}

func slowGreet(phrase string, doneChan chan bool) {
	time.Sleep(3 * time.Second) // simulate a slow, long-taking task
	fmt.Println("Hello!", phrase)
	doneChan <- true
}


//run in parallel
func main() {
	// greet("Nice to meet you!")
	// greet("How are you?")
	// slowGreet("How ... are ... you ...?")
	// greet("I hope you're liking the course!")

	// run the slowGreet function in a separate goroutine
	// go greet("Nice to meet you!")
	// go greet("How are you?")
	// go slowGreet("How ... are ... you ...?")
	// go greet("I hope you're liking the course!")

	//Nothing will be printed because the main function will exit before the goroutines have a chance to run. 
	// To prevent this, we can add a sleep at the end of the main function to give the goroutines time to complete their tasks.

	//Creating a Channel
	done := make(chan bool)
		go slowGreet("How ... are ... you ...?", done)
		<-done
	}
	

