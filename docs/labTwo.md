# Lab 2 - Go Concurrency Essentials

## Copyright

Original templates: Dr Joseph Kehoe
Modifications: Sean McGrath, 2026

## Source

- [mutex.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labTwo/mutex.go)
- [atomic.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labTwo/atomic.go)
- [signalling.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labTwo/signalling.go)
- [sem-ex.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labTwo/sem-ex.go)
- [semaphore.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labTwo/semaphore.go)

## How it works

### Mutex

A mutex is used to ensure only one goroutine can update
the shared variable at a time.

### Atomic

An atomic variable allows the shared counter to be
updated safely without using a mutex.

### Signalling

A channel is used to synchronise two goroutines so
both complete Part A before beginning Part B.

### Semaphore

A custom semaphore is implemented using a buffered channel
with acquire and release methods. A maximum of 5 goroutines
can perform their tasks at the same time.

### Collatz Conjecture

A semaphore limits the number of goroutines calculating
the steps required for numbers to reach 1.

## Verification

- mutex.go and atomic.go should output 10000.
- signalling.go should complete both Part A tasks before Part B.
- semaphore.go should execute all 20 tasks.
- sem-ex.go should output an array of 64 integers.

All five programs were successfully tested.