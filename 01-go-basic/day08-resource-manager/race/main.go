package main

import "sync"

var count int

func main() {
	var wg sync.WaitGroup

	for i :=0; i< 100; i++{
		wg.Add(1)

		go func() {
			defer wg.Done()
			count++
		}()
	}
	wg.Wait()
}
