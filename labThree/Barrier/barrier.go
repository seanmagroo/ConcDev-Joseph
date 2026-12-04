//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.



//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Sean McGrath
//--------------------------------------------

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
	"golang.org/x/sync/semaphore"
)


// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, wg *sync.WaitGroup, arrived *int, totalRoutines int, theLock *sync.Mutex, sem *semaphore.Weighted, ctx context.Context) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A",goNum)
	//we wait here until everyone has completed part A
	theLock.Lock() //lock mutex, only one go routine able to update arrived at one time
	*arrived++
	if *arrived == totalRoutines { //open barrier if all of the go routines are arrived
		sem.Release(1)
	}
	theLock.Unlock()

	sem.Acquire(ctx, 1) //wait till the barrier is open
	sem.Release(1)//allow next go routine to go through the barrier

	fmt.Println("PartB",goNum)
	wg.Done()
	return true
}


func main() {
	totalRoutines:=10
	arrived:=0 //go routines that reached the barrier
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	ctx := context.TODO()
	var theLock sync.Mutex
	sem := semaphore.NewWeighted(1)
	sem.Acquire(ctx, 1)//acquire to close the barrier
	for i := range totalRoutines {//create the go Routines here
		go doStuff(i, &wg, &arrived, totalRoutines, &theLock, sem, ctx)
	}

	wg.Wait() //wait for everyone to finish before exiting
}