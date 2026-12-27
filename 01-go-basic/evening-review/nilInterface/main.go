package main

import (
	"fmt"
)

type Resource interface {
	GetName() string
}

type Node struct {
	Name string
}

func (n *Node) GetName() string {
	if n == nil {
		return "nil node"
	}
	return n.Name
}

func main() {
	var r Resource
	
	fmt.Println("r == nil:", r == nil)

	var node *Node

	r = node

	fmt.Println("r == nil:", r == nil )
	fmt.Println("resource name:", r.GetName())
}
