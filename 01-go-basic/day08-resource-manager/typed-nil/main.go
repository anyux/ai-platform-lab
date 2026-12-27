package main

import "fmt"

type Resource interface {
	GetName() string
}

type Node struct {
	Name string
}

func (n *Node) GetName() string {
	return n.Name
}

func main() {
	var node *Node
	var r Resource = node

	fmt.Printf("node type: %T\n", node)
	fmt.Printf("node value: %v\n", node)
	fmt.Println("node == nil: ", node == nil)

	fmt.Printf("r type: %T\n", r)
	fmt.Printf("r value: %v\n", r)
	fmt.Println("r == nil: ", r == nil)

	fmt.Println(r.GetName())

}
