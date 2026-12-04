Concurrent Development - Lab 3

1. License

    MIT License included in repository root

2. Authors
    
    Template Dr Joseph Kehoe

    Sean McGrath
    
    Assistance received by Dorian Nowacki and Runge Wang

3. Installation and Running

    open terminal in Barrier directory. Run the following commands in order to install the dependencies required:
    go mod download

    The program is run by using the following command:
    go run barrier.go

4. Requirements

    go
    golang.org/x/sync/semaphore

5. TO DO 
    
    //

6. Files

barrier.go - barrier implementation
go.mod - module config
go.sum - dependencies
README - documentation

7. Expected Results

The 10 go routines should be completed inn part A before any of the go routines for part B begin. Mutex used to protect the counter shared between all routines and semaphore is used to control the access through the barrier 
## GitHub Repository 
 
https://github.com/seanmagroo/ConcDev-Joseph
