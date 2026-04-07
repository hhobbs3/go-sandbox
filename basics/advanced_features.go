package basics

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SelectExample demonstrates using select with channels.
func SelectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	for range 2 {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}
}

// MutexExample demonstrates sync.Mutex usage.
func MutexExample() {
	var mu sync.Mutex
	count := 0
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			count++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("count:", count)
}

// ContextExample demonstrates context cancellation.
func ContextExample() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan string)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ch <- "cancelled"
				return
			default:
				ch <- "working"
				return
			}
		}
	}()
	fmt.Println(<-ch)
	cancel()
}

// BlankIdentifierExample demonstrates use of the blank identifier.
func BlankIdentifierExample() {
	_, b := 1, 2
	fmt.Println("b:", b)
}
