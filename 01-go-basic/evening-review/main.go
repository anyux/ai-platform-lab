package main

import "fmt"

type Node struct {
	Name string
	Status string
}

type Resource interface {
	GetName() string
}

// pointer receiver
func (n *Node) GetName() string {
	return n.Name
}

func printResource(r Resource) {
	fmt.Println(r.GetName())
}

func main() {
	node := Node{
		Name: "zhengjieops-ms1",
		Status: "Ready",
	}
	
	fmt.Println(node.GetName())

	fmt.Println((&node).GetName())

	printResource(&node)
}
