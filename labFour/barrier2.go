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
// Description: Reusable barrier + atomic variable added
// Issues:
// None I hope
//1. Change mutex to atomic variable
//2. Make it a reusable barrier
//--------------------------------------------

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)


// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, arrived *atomic.Int64, max int, wg *sync.WaitGroup,theChan chan bool,theChan2 chan bool) bool {
	for iteration:=0;iteration<3;iteration++ {
		time.Sleep(time.Second)
		fmt.Println("Part A",goNum,"Iteration",iteration+1)
		//we wait here until everyone has completed part A
		if arrived.Add(1) == int64(max) {//last to arrive -signal others to go
			<-theChan2
			theChan <-true
		}

		<-theChan
		theChan <- true

		if arrived.Add(-1) == 0 {
			<-theChan
			theChan2 <-true
		}

		<-theChan2
		theChan2 <-true

		fmt.Println("PartB",goNum,"Iteration",iteration+1)
	}
	wg.Done()
	return true
}//end-doStuff


func main() {
	totalRoutines:=10
	var arrived atomic.Int64
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	theChan := make(chan bool,1)
	theChan2 := make(chan bool,1)
	theChan2 <-true
	for i := range totalRoutines {//create the go Routines here
		go doStuff(i, &arrived, totalRoutines, &wg, theChan,theChan2)
	}	
	wg.Wait() //wait for everyone to finish before exiting
}//end-main