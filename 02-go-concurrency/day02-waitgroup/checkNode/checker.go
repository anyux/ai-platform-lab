package main

import (
	"fmt"
	"sync"
	"time"
)

func CheckNode(node Node) {
	fmt.Printf("start checking node: %s\n", node.Name)

	time.Sleep(node.Duration)

	fmt.Printf("finished check node: %s\n", node.Name)
}

func CheckNodesSequential(nodes []Node) {

	for i, _ := range nodes {

		CheckNode(nodes[i])

	}

}

func CheckNodesConcurrent(nodes []Node) {
	var wg sync.WaitGroup

	wg.Add(len(nodes))

	for _, node := range nodes {

		go func(n Node) {

			defer wg.Done()

			CheckNode(n)
		}(node)
	}

	wg.Wait()

}
