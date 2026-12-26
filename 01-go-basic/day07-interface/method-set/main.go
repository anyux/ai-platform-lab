package main

import "fmt"

type Resource interface {
	GetName() string
	SetStatus(string)
}

type Node struct {
	Name   string
	Status string
}

func (n *Node) GetName() string {
	return n.Name
}

func (n *Node) SetStatus(status string) {
	n.Status = status
}

func printResource(r Resource) {
	fmt.Println(r.GetName())
}

func main() {
	node := Node{
		Name:   "zhengjieops-ms1",
		Status: "Ready",
	}
	//printResource(node)
	printResource(&node)

	node.SetStatus("NotReady")
	fmt.Printf("%+v\n", node)
}
