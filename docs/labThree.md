# Lab 3 - Simple Barrier

## Copyright

Original template: Copyright (C) 2024 Dr Joseph Kehoe

Modifications: Sean McGrath, 2026

Licensed under the GNU General Public License v3 or later.

## Source

- [barrier.go](https://github.com/seanmagroo/ConcDev-Joseph/blob/main/labThree/Barrier/barrier.go)

## How it works

10 goroutines are created and each completes Part A
before reaching the barrier.

A mutex is used to protect the shared counter and ensure
only one goroutine can update it at a time.

The semaphore blocks the goroutines until all 10 have
reached the barrier. The last goroutine opens the barrier,
allowing all goroutines to proceed to Part B.

## Verification

All 10 Part A messages should appear before any Part B
messages.

The program was successfully tested and no race conditions
were detected using the Go race detector.