package main

import "fmt"

type Node struct {
    Name   string
    Status string
}

func (n *Node) ChangeStatus(status string) {
    n.Status = status
}

func main() {
	nodes := []*Node{
    {Name: "ms1", Status: "Ready"},
    {Name: "ms2", Status: "Ready"},
}

for _, node := range nodes {
    node.ChangeStatus("NotReady")
}

for _, node := range nodes {
    fmt.Println(node.Name, node.Status)
}

}
