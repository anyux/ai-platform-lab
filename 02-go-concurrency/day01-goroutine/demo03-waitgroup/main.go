package main

import (
	"fmt"
	"time"
	"sync"
)

func checkNode(name string, seconds int) {
	fmt.Println("Start:", name)

	time.Sleep(time.Duration(seconds)* time.Second)

	fmt.Println("Finished:", name)
}

func main() {
	var wg sync.WaitGroup

	start := time.Now()
	wg.Add(3)

	go func() {
		defer wg.Done()
		checkNode("ms1", 1)
	}()

	go func() {
		defer wg.Done()
		checkNode("ms2", 3)
	}()

	go func() {
		defer wg.Done()
		checkNode("ms3", 5)
	}()

	wg.Wait()

	fmt.Println("All tasks completed")
	fmt.Println("Total:",time.Since(start))
}
