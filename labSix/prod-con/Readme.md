Concurrent Development - Lab 6

1. License

    MIT License included in repository root

2. Authors
    
    Template Dr Joseph Kehoe

    Sean McGrath
    
    Assistance received by Dorian Nowacki and Runge Wang

3. Installation and Running

    Open a terminal in prod-con folder in labSix. Compile the program with the following command in the terminal:
    g++ -std=c++11 -pthread main.cpp Semaphore.cpp -o prod-con.exe

    The program can then be executed by running the following command:
    prod-con.exe

4. Requirements

    C++
    G++

5. TO DO 
    
    //

6. Files

    main.cpp - producer consumer 
    Event.h - event class
    SafeBuffer.h - thread safe buffer 
    Semaphore.cpp - semaphore
    Semaphore.h - semaphore declaration
    README - documentation

7. Expected Results

50 producers threads produce total of 500 events consumed by 50 consumers. Semaphores used to stop the buffer from exceeding capacity of 20 and multiple threads from updating buffer at the same time. No deadlock should occur 
## GitHub Repository 
 
https://github.com/seanmagroo/ConcDev-Joseph
