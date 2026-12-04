# Lab 1 - Signalling and Mutual Exclusion

## Copyright

Original template: Dr Joseph Kehoe
Modifications: Sean McGrath, 2026

## Source

- [helloThreads.cpp](helloThreads.cpp)
- [mutualEx.cpp](mutualEx.cpp)
- [Semaphore.cpp](Semaphore.cpp)
- [Semaphore.h](Semaphore.h)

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