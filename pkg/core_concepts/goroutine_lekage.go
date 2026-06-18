package coreconcepts

import (
	"fmt"
	"time"
)

// deadloack
// the whole app is stuck and wait forever

// Goroutine leak:
// A goroutine is blocked forever and never exits.
// Example: waiting to receive from a channel when no one will send.

// It can be handled by:
// 1. timeout
// 2. context cancellation
// 3. closing the channel

// Close channel when:
// - sender is done sending
// - receivers need to know no more data is coming
// - you use range over channel

// Do not close channel when:
// - you only send/receive one value
// - multiple senders are still active
// - receiver does not own the channel
// - you think it is needed to free memory

func Goroutine_lekage() {
	ch := make(chan int)

	go work(ch)

	time.Sleep(3 * time.Second)

	fmt.Println("main finished")

}

func work(ch chan int) {

	fmt.Println("worker started")

	// waiting forever as no one sending data to the channel
	// data := <-ch:
	// fmt.Println("received:", data)

	// handling go routine leakage with
	// 1. timeout 2. closing the channel

	select {
	case data := <-ch:
		fmt.Println("received:", data)
	case <-time.After(time.Second * 2):
		fmt.Println("time out exceeded")
	}
}
