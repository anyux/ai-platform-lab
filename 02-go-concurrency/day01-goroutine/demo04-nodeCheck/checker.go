package main

import (
	"fmt"
	"time"
)

func (n Node) nodeCheck() string {
	fmt.Printf("check node name: %s started\n", n.Name)

	time.Sleep(n.Duration)
	fmt.Printf("check node name: %s finshed\n", n.Name)

	return n.Status
}
