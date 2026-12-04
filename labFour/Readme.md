Concurrent Development - Lab 4

1. License

    MIT License included in repository root

2. Authors
    
    Template Dr Joseph Kehoe

    Sean McGrath
    
    Assistance received by Dorian Nowacki and Runge Wang

3. Installation and Running

    open terminal in labFour directory. The programs can be run using these commands in the terminal:
    go run barrierStruct.go
    go run barrier2.go

4. Requirements

    go

5. TO DO 
    
    //

6. Files

    barrierStruct.go - barrier using struct
    barrier2.go - reusable barrier with atomic variable
    README - documentation

7. Expected Results

    barrierStruct.go completes all 5 go routines in part A and only then begins part b
    barrier2.go completes all 10 go routines in part A and then begins Part B in the three iterations. Atomic variable is used to update the shared counter and two channels allow for the bariier to be used in the 3 iterations 
## GitHub Repository 
 
https://github.com/seanmagroo/ConcDev-Joseph
