# Lab 4 - Reusable Barrier

## Copyright

Original template: Copyright (C) 2024 Dr Joseph Kehoe (barrier2.go)

Modifications: Sean McGrath, 2026

barrier2.go is licensed under the GNU General Public License v3 or later.

## Source

- [barrierStruct.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labFour/barrierStruct.go)
- [barrier2.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labFour/barrier2.go)

## How it works

### Barrier Struct

A struct containing a mutex, channel and shared counter
is used to synchronise 5 goroutines.

### Reusable Barrier

An atomic variable replaces the mutex to safely update
the shared counter.

Two buffered channels act as turnstiles, allowing the
barrier to reset and be reused across multiple iterations.

10 goroutines pass through the barrier 3 times.

## Verification

barrierStruct.go should complete all 5 Part A tasks
before beginning Part B.

barrier2.go should complete all 10 Part A tasks before
beginning Part B in each of the 3 iterations.

Both programs were successfully tested.