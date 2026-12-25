package main

import "fmt"

type Resource interface {
	GetName() string
	GetStatus() string
}

type Node struct {
	Name string
	Status string
}

type Pod struct {
	Name string
	Status string
}

func (n Node) GetName() string {
	return n.Name
}

func (n Node) GetStatus() string {
	return n.Status
}

func (p Pod) GetName() string {
	return p.Name
}

func (p Pod) GetStatus() string {
	return p.Status
}

func printResource(r Resource) {
	fmt.Println("Name:", r.GetName())
	fmt.Println("Status:", r.GetStatus())
}



func main() {
	node := Node{
		Name: "zhengjieops-ms1",
		Status: "Ready",
	}
	pod := Pod{
		Name: "nginx-pod",
		Status: "Running",
	}
	printResource(node)
	fmt.Println("===================")
	printResource(pod)

}
