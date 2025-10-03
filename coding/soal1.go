package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func Soal1() {
	var wg sync.WaitGroup
	counter := &Counter{}

	numGoroutines := 100
	numIncrements := 1000

	for range numGoroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range numIncrements {
				counter.Inc()
			}
		}()
	}

	wg.Wait()

	fmt.Println("Final Counter:", counter.Value())
}
