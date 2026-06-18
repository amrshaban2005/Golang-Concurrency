package coreconcepts

import (
	"context"
	"fmt"
	"time"
)


// How do you stop a goroutine? 
// How do you shutdown workers gracefully?

// context.Context:
// Context is used to pass cancellation signals, timeout/deadline,
// and request-scoped values between functions.

// It is usually passed as the first parameter.

// Why use context?
// If the request is cancelled, timeout happens, or the app is shutting down,
// the context can tell DB queries, RabbitMQ publish, gRPC calls, etc. to stop.

// Example:
// handler receives request context
// service passes it to repository
// repository passes it to DB

// context.Background():
// Used as a root/base context, usually in main function or background workers.

// context.WithCancel():
// Creates a context that can be cancelled manually.

// context.WithTimeout():
// Creates a context that is automatically cancelled after a specific time.

// Important:
// Do not store context inside structs.
// Pass it through function parameters.

func worker_context(ctx context.Context) {

	for {

		select {

		case <-ctx.Done():
			fmt.Println("worker stopped")
			return

		default:
			fmt.Println("working...")
			time.Sleep(time.Second)
		}
	}
}

func ContextCancellation() {

	ctx, cancel := context.WithCancel(context.Background())

	go worker_context(ctx)

	time.Sleep(5 * time.Second)

	cancel()

	time.Sleep(time.Second)
}