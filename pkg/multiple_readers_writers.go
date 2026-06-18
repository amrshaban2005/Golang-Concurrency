package pkg

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

// sync.Mutex:
// Use Mutex when only one goroutine can access shared data at a time.
// It does not separate read and write.
// Both reading and writing use Lock().
// This means even multiple readers must wait one by one.

// Mutex rule:
// Lock + Lock = not allowed together
// Only one goroutine can enter the critical section.

// sync.RWMutex:
// Use RWMutex when you have many reads and few writes.
// It separates read locks from write locks.

// RLock():
// Used for read-only operations.
// Multiple goroutines can read at the same time using RLock().

// Lock():
// Used for write/update/delete operations.
// Only one writer can write at a time.
// While a writer has Lock(), all readers using RLock() must wait.

// RWMutex rules:
// RLock + RLock = allowed together
// RLock + Lock  = not allowed together
// Lock + Lock   = not allowed together

// Important:
// Different goroutines do not matter.
// What matters is they are using the same Mutex/RWMutex
// to protect the same shared resource.

// Simple idea:
// Mutex  = one goroutine at a time for everything.
// RWMutex = many readers together OR one writer alone.

type Store struct {
	data map[int]string
	mu   sync.RWMutex
}

func Reader_Writer() {

	store := &Store{
		data: make(map[int]string),
	}

	var wg sync.WaitGroup

	numberOfReaders := 5
	numberOfWriters := 3

	// Writers
	for i := 0; i < numberOfWriters; i++ {

		wg.Add(1)

		go writer(
			store,
			i,
			&wg,
		)
	}

	// Readers
	for i := 0; i < numberOfReaders; i++ {

		wg.Add(1)

		go reader(
			store,
			i%3,
			&wg,
		)
	}

	wg.Wait()

	fmt.Println("All operations finished")
}

func writer(
	store *Store,
	key int,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	store.mu.Lock()

	defer store.mu.Unlock()

	value := "value-" + strconv.Itoa(key)

	store.data[key] = value

	fmt.Printf(
		"Writer wrote key=%d value=%s\n",
		key,
		value,
	)

	time.Sleep(time.Second)
}

func reader(
	store *Store,
	key int,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	time.Sleep(500 * time.Millisecond)

	store.mu.RLock()

	defer store.mu.RUnlock()

	value, ok := store.data[key]

	if ok {

		fmt.Printf(
			"Reader read key=%d value=%s\n",
			key,
			value,
		)

	} else {

		fmt.Printf(
			"Reader read key=%d NOT FOUND\n",
			key,
		)
	}
}
