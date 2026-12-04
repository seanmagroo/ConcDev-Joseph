package main

import (
    "fmt"
    "sync"
    "time"
)

//make struct containing channel
//add init, acquire and release
type semaphore struct {
	theCounter chan struct{}
}

func (sem *semaphore) init(max int) {
	sem.theCounter = make(chan struct{}, max)
}

func (sem *semaphore) acquire() {
	sem.theCounter <- struct{}{}
}

func (sem *semaphore) release() {
	<-sem.theCounter
}

func main() {
    maxGoroutines := 5
    var semaphore semaphore
    semaphore.init(maxGoroutines)

    var wg sync.WaitGroup
    for i := 0; i < 20; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            semaphore.acquire()
            defer semaphore.release()

            // Simulate a task
            fmt.Printf("Running task %d\n", i)
            time.Sleep(2 * time.Second)
        }(i)
    }
    wg.Wait()
}