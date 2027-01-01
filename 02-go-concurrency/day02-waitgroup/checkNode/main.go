package main

import (
	"fmt"
	"time"
)

func main() {
	nodes := []Node{
		{Name: "ms1", Role: "control-plane", Duration: 1 * time.Second},
		{Name: "ms2", Role: "control-plane", Duration: 2 * time.Second},
		{Name: "ms3", Role: "control-plane", Duration: 3 * time.Second},
		{Name: "no1", Role: "worker", Duration: 1 * time.Second},
		{Name: "no2", Role: "worker", Duration: 2 * time.Second},
		{Name: "no3", Role: "worker", Duration: 3 * time.Second},
	}

	fmt.Println("CheckNodesConcurrent: ")

	time1 := time.Now()

	CheckNodesConcurrent(nodes)
	fmt.Printf("Total %s\n", time.Since(time1))

	fmt.Println("CheckNodesSequential: ")
	time2 := time.Now()

	CheckNodesSequential(nodes)

	fmt.Printf("Total %s\n", time.Since(time2))

}
