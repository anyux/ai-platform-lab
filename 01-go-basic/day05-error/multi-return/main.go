package main

import (
	"fmt"
	"errors"
)

type Node struct {
	Name string
	Status string
}

var ErrNodeNotFound = errors.New("node not found")

var nodes = []Node{
	{Name: "ms1",Status: "Ready"},
	{Name: "ms2",Status: "Ready"},
	{Name: "ms3",Status: "NotReady"},
}

func findNode(name string) (*Node,error){
	for i := range nodes {
		if nodes[i].Name == name {
			return &nodes[i],nil
		}
	}
	return nil,ErrNodeNotFound
}

func getNodeStatus(name string) (string,error){
	node,err := findNode(name)
	
	if err != nil {
		return "",fmt.Errorf("get node status %q: %w", name, err)
	}
	return node.Status, nil
}

func updateNodeStatus(name string, status string) error {
	node , err := findNode(name)
	if err != nil {
		return fmt.Errorf("update node status %q: %w", name, err)
	}
	node.Status = status
	return nil
}

func getNode(name string) (*Node ,error) {
	return findNode(name)
}


func main() {
	testNodes := []string{"ms1","ms2","ms3","ms4","ms5",}
	for _,node := range testNodes {
		status,err := getNodeStatus(node)
		if err != nil {
			fmt.Println(err)
		}else {
		fmt.Printf("%s ---> %s\n",node,status)
		}
	}

	fmt.Println("===== Before Update ======")

	node,err := findNode("ms1")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(node)

	fmt.Println("===== Update Node ======")

	err = updateNodeStatus("ms1","NotReady")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("===== After Updated  ======")

	node,err = findNode("ms1")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(node)


}
