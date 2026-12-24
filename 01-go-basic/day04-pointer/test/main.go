package main

import "fmt"

type Node struct {
	Name string
	Status string
}

func (n *Node) PrintInfo(){
     fmt.Println(n.Name,"====",n.Status)
}

func main(){
	nodes := []Node{
		{Name: "ms1", Status: "Ready"},
		{Name: "ms2", Status: "Ready"},
	}

	for _,node := range nodes {
		node.Status = "NotReady"
	}

	for _,node := range nodes {
        	node.PrintInfo()
        }

	for i := range nodes {
		nodes[i].Status = "NotReady"
	}

	for _,node := range nodes {
        	node.PrintInfo()
        }

}


