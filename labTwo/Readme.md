Concurrent Development - Lab 2

1. License

    MIT License included in repository root

2. Authors
    
    Template Dr Joseph Kehoe

    Sean McGrath
    
    Assistance received by Dorian Nowacki and Runge Wang

3. Installation and Running

    Open terminal in labTwo directory. Run the following commands in order to install required dependency:
    go mod download

    The individual programs can the be run using the following
    go run mutex.go
    go run atomic.go
    go run signalling.go
    go run sem-ex.go
    go run semaphore.go

4. Requirements

    go 
    golang.org/x/sync/semaphore

5. TO DO 
    
    //

6. Files

    mutex.go - mutual exclusion with mutex
    atomic.go - atomic variable updating
    signalling.go - signalling using channels
    sem-ex.go - semaphore using Collatz
    semaphore.go - custom semaphore 
    go.mod - module config
    go.sum - dependencies
    README - documentation

7. Expected Results

    mutex.go and atomic.go should return 10000
    signalling.go should complete both of part A before any of Part B starts
    sem-ex.go returns 64 integers in an array
    semaphore.go should execute 20 tasks, a max of 5 dhould be running at one time 
## GitHub Repository 
 
https://github.com/seanmagroo/ConcDev-Joseph
