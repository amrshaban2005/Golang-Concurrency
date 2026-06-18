package pkg

import (
	"fmt"
	"sync"
	"time"
)

// container/heap Summary:
//
// container/heap is a Go package that provides the heap algorithm.
// It does not know my custom data type, so I must define how my queue works.

// To use container/heap, my type must implement:
// Len()
// Less()
// Swap()
// Push()
// Pop()

// Custom queue type:
// type TaskPriorityQueue []*Task

// Len():
// Returns how many items are in the queue.

// Less():
// Defines priority.
// Example:
// Earlier ExecuteAt time means higher priority.

// Swap():
// Swaps two items.
// The heap package uses it internally to reorder items.

// My Push():
// Adds an item to my slice.
// It only appends the item.
// It does not do the heap ordering by itself.

// heap.Push():
// This is the function from Go's heap package.
// It calls my Push() method,
// then uses Less() and Swap() to reorder the heap correctly.

// My Pop():
// Removes the last item from my slice.
// This looks strange, but it is correct because heap.Pop()
// first moves the highest-priority item to the end.

// heap.Pop():
// This is the function from Go's heap package.
// It moves the highest-priority item to the end,
// reorders the remaining heap,
// then calls my Pop() method.

// Important:
// I define the rules.
// container/heap runs the algorithm.

// In this scheduler:
// heap.Push() adds a task and keeps tasks ordered.
// heap.Pop() returns the task with the earliest ExecuteAt time.

type Task struct {
	ID    int
	Delay time.Duration
}

func worker_scheduler(
	id int,
	jobs <-chan Task,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	for task := range jobs {

		fmt.Printf(
			"Worker %d executing Task %d at %s\n",
			id,
			task.ID,
			time.Now().Format("15:04:05"),
		)
	}
}

func scheduleTask(
	task Task,
	jobs chan Task,
) {

	time.Sleep(task.Delay)

	jobs <- task
}

func Task_Scheduler() {

	jobs := make(chan Task)

	var wg sync.WaitGroup

	// start workers
	for i := 1; i <= 3; i++ {

		wg.Add(1)

		go worker_scheduler(
			i,
			jobs,
			&wg,
		)
	}

	// schedule tasks
	go scheduleTask(
		Task{
			ID:    1,
			Delay: 2 * time.Second,
		},
		jobs,
	)

	go scheduleTask(
		Task{
			ID:    2,
			Delay: 5 * time.Second,
		},
		jobs,
	)

	go scheduleTask(
		Task{
			ID:    3,
			Delay: 1 * time.Second,
		},
		jobs,
	)

	time.Sleep(7 * time.Second)

	close(jobs)

	wg.Wait()
}
