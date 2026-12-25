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

func printResource(r Resource) {
	fmt.Println(r.GetName())
}

func main() {
	node := Node {
		Name: "zhengjieops-ms1",
	}
	printResource(&node)
	//printResource(node)

}
