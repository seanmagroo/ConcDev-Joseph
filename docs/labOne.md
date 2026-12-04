# Lab 1 - Signalling and Mutual Exclusion

## Copyright

Original template: Dr Joseph Kehoe
Modifications: Sean McGrath, 2026

## Source

- [helloThreads.cpp](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labOne/helloThreads.cpp)
- [mutualEx.cpp](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labOne/mutualEx.cpp)
- [Semaphore.cpp](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labOne/Semaphore.cpp)
- [Semaphore.h](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labOne/Semaphore.h)

## Signalling

The semaphore is initialised to 0. The second task waits
until the first task signals the semaphore after printing
its message.

## Mutual Exclusion

100 threads increment a shared variable 1000 times each.
The semaphore is initialised to 1 so only one thread can
update the shared variable at a time.

## Verification

The signalling program should print the first task's
message before the second task's message.

The mutual exclusion program should return 100000.

Both programs compiled and executed successfully.