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
    node := Node{
        Name:   "ms1",
        Status: "Ready",
    }

    node2 := &node

    node2.ChangeStatus("NotReady")

    fmt.Println(node.Status)
    fmt.Println(node2.Status)
}
