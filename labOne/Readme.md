Concurrent Development - Lab 1

1. License

    MIT License included in repository root

2. Authors
    
    Template Dr Joseph Kehoe

    Sean McGrath
    
    Assistance received by Dorian Nowacki and Runge Wang

3. Installation and Running

    Open terminal in labOne directory. Run mingw32-make to compile both programs.
    The individual programs can then be run using the following commands:
    
    helloThreads.exe
    mutualEx.exe

    Executables can then be removed using

    mingw32-make CLEAN

4. Requirements

    C++ 11
    G++
    GNU Make
    Windows

5. TO DO 

//

6. Files

    helloThreads.cpp - signalling
    mutualEx.cpp - mutual exclusion
    Semaphore.cpp - semaphore
    Semaphore.h - semaphore declaration
    Makefile - compilation
    Makefile1 - example makefile
    Makefile2 - example makefile
    Makefile3 - example makefile
    README - documentation

7. Expected Results

    helloThreads.cpp uses a semaphore to print the message of the first task before printing the message of the second task
    mutualEx.cpp creates 100 threads which increment one variable 1000 times. A semaphore is used to make sure only one thread can update it at one time and the final result should be 100000  
## GitHub Repository 
 
https://github.com/seanmagroo/ConcDev-Joseph
