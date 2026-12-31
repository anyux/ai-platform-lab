package main

import (
	"fmt"
	"sync"
	"time"
)

type Node struct {
	Name     string
	Role     string
	Status   string
	Duration time.Duration
}

func main() {
	start := time.Now()

	var wg sync.WaitGroup

	nodes := []Node{
		{Name: "ms1", Role: "control-plane", Status: "Ready", Duration: 1 * time.Second},
		{Name: "ms2", Role: "control-plane", Status: "NotReady", Duration: 2 * time.Second},
		{Name: "ms3", Role: "control-plane", Status: "Ready", Duration: 1 * time.Second},
		{Name: "no1", Role: "worker", Status: "Ready", Duration: 2 * time.Second},
		{Name: "no2", Role: "worker", Status: "NotReady", Duration: 1 * time.Second},
		{Name: "no3", Role: "worker", Status: "Ready", Duration: 2 * time.Second},
	}

	wg.Add(len(nodes))

	for _, node := range nodes {
		go func() {
			defer wg.Done()
			node.nodeCheck()
		}()

	}
	wg.Wait()

	fmt.Println("All tasks completed")
	fmt.Println("Total:", time.Since(start))

}
