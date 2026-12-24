package main

import "fmt"

type Node struct {
	Name string
	Status string
}

// value transtion
func changeStatusValue(node Node) {
	node.Status = "NotReady"
}

// pointer transtion
func changeStatusPointer(node *Node) {
	node.Status = "NotReady"
}

func main() {
	node1 := Node{
		Name: "zhengjieops-ms1",
		Status: "Ready",
	}
	node2 := Node{
		Name: "zhengjieops-ms2",
		Status: "Ready",
	}
	fmt.Println("===== Before =====")
	fmt.Println("node1:", node1.Status)
	fmt.Println("node2:", node2.Status)

	changeStatusValue(node1)

	changeStatusPointer(&node2)

	fmt.Println("===== After =====")
	fmt.Println("node1:", node1.Status)
	fmt.Println("node2:", node2.Status)

}

