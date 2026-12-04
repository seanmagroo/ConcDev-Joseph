# Lab 6 - Producer-Consumer

## Copyright

Original template: Dr Joseph Kehoe, 2019

Modifications: Sean McGrath, 2026

Licensed under the GNU General Public License v3 or later
as specified in the original template headers.

## Source

- [main.cpp](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labSix/prod-con/main.cpp)
- [Event.h](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labSix/prod-con/Event.h)
- [SafeBuffer.h](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labSix/prod-con/SafeBuffer.h)
- [Semaphore.cpp](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labSix/prod-con/Semaphore.cpp)
- [Semaphore.h](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labSix/prod-con/Semaphore.h)

## How it works

50 producer threads create a total of 500 events which
are consumed by 50 consumer threads.

A thread safe buffer with a capacity of 20 is implemented
using a queue and three semaphores.

The spaces semaphore prevents producers from adding
events when the buffer is full.

The items semaphore prevents consumers from removing
events when the buffer is empty.

The mutex semaphore prevents multiple threads from
updating the buffer at the same time.

## Verification

The program should produce and consume 500 events
and terminate without deadlock.

The program was successfully compiled and executed.
Some console messages overlap due to multiple consumer
threads printing simultaneously.