# Lab 5 - Dining Philosophers

## Copyright

Original template: Dr Joseph Kehoe, 2024

Modifications: Sean McGrath, 2026

Licensed under the GPL as specified in the original template.

## Source

- [dinPhil.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labFive/dinPhil.go)

## How it works

5 philosophers continuously think, acquire forks, eat
and release their forks.

Buffered channels are used to represent the forks and
prevent multiple philosophers from using the same fork
at the same time.

The last philosopher acquires the forks in reverse order
to remove the circular dependency and prevent deadlock.

## Verification

All 5 philosophers should be able to continuously think
and eat without deadlock occurring.

The program was successfully tested and runs indefinitely.
It can be stopped using Ctrl + C.