package coreconcepts

import (
	"fmt"
	"sync"
	"time"
)

// Unbuffered channel:
// The sender blocks until there is a receiver.
// The receiver blocks until there is a sender.

// Buffered channel:
// The sender can send without a receiver only if the buffer has free space.
// The receiver can receive without a sender only if the buffer already has data.

// If the sender sends more values than the buffer capacity,
// it blocks until space becomes available.
// If no goroutine receives from the channel, this can cause a deadlock.
//A buffered channel receiver cannot receive if there is no sender and the buffer is empty.

func ChannelBlockingBehavior() {

	// This creates a slice of nil channels. We need to initialize each channel before using it.
	// Sending/receiving on a nil channel blocks forever.
	// So, if we try to send or receive on any of these channels without initializing them, the program will block indefinitely.
	var ch = make([]chan int, 3)

	// Initialize each channel in the slice
	for i := 0; i < len(ch); i++ {
		ch[i] = make(chan int)
	}
	var wg sync.WaitGroup

	wg.Add(2)
	go assign(&wg, ch)
	go print(&wg, ch)

	wg.Wait()
	fmt.Println("process is finished!")

}

func assign(wg *sync.WaitGroup, ch []chan int) {
	defer wg.Done()

	for i := 0; i < len(ch); i++ {
		ch[i] <- i
		time.Sleep(1 * time.Second)
		fmt.Println("assigning = ", i)
	}
}

func print(wg *sync.WaitGroup, ch []chan int) {

	defer wg.Done()

	for i := 0; i < len(ch); i++ {
		fmt.Println("here it is = ", <-ch[i])
		time.Sleep(1 * time.Second)
	}
}
