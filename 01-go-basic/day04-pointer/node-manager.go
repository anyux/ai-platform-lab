package main

import "fmt"

type Node struct {
	Name string
	IP string
	Role string
	Version string
	Status string
}

func changeNodeStatus(node *Node, status string) {
	node.Status=status
}

func isNotReady(node *Node) bool {
	state := false
	if node.Status == "Ready" {
		state = true
	}
	return state
}

func resetNode(node *Node) {
	node.Status = "NotReady"
}

func main(){
     node := Node{
	     Name: "zhengjieops-ms1",
	     IP: "192.168.255.101",
	     Role: "control-plane",
	     Version: "v1.35.4",
	     Status: "Ready",
     }
     changeNodeStatus(&node,"NotReady")
     
     fmt.Println(node.Status)

     fmt.Println(isNotReady(&node))

     resetNode(&node)

     fmt.Println(node.Status)

}
