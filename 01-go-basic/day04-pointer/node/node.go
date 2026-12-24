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

func isNodeReady(node *Node) bool {
	return node.Status == "Ready" 
}

func resetNode(node *Node) {
	node.Status = "NotReady"
}

func (n *Node) ChangeStatus(status string){
	n.Status = status
}

func (n *Node) IsReady() bool {
	return n.Status == "Ready"
}

func (n *Node) PrintInfo() {
	   fmt.Println("Name:",n.Name)
	   fmt.Println("IP:",n.IP)
	   fmt.Println("Role:",n.Role)
	   fmt.Println("Version:",n.Version)
	   fmt.Println("Status:",n.Status)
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

     fmt.Println(isNodeReady(&node))

     changeNodeStatus(&node,"Ready")
     fmt.Println(node.Status)
     

     resetNode(&node)

     fmt.Println(node.Status)
     
     node.ChangeStatus("NotReady")

     fmt.Println(node.IsReady())

     node.PrintInfo()

}
