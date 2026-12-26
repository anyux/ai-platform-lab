package main

import "fmt"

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
	var node *Node
	var r Resource

	fmt.Printf("node: %v\n", node)
	fmt.Printf("node type: %T\n", node)
	fmt.Println("node ==  nil:", node == nil)

	fmt.Printf("r: %v\n", r)
	fmt.Printf("r type: %T\n", r)
	fmt.Println("r == nil:", r == nil)

	r = node

	fmt.Println("===== After Assignment ======")

	fmt.Printf("r: %v\n", r)
	fmt.Printf("r type: %T\n", r)
	fmt.Println("r == nil: ", r == nil)

	fmt.Println(r.GetName())
}
