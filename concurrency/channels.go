package concurrency

import "fmt"

func worker(done chan bool) {

	fmt.Println("working...")

	done <- true
}

func ChannelExample() {

	done := make(chan bool)

	go worker(done)

	<-done

	fmt.Println("finished")
}