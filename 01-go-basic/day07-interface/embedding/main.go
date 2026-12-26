package main

import "fmt"

type Resource interface {
	GetName() string
	GetStatus() string
}

type NodeResource interface {
	Resource
	GetIP() string
}

type Node struct {
	Name   string
	Status string
	IP     string
}
type Pod struct {
	Name   string
	Status string
	IP     string
}

//type Unknown struct {
//	Name string
//	Status string
//	IP string
//}

func (p Pod) GetName() string {
	return p.Name
}

func (p Pod) GetStatus() string {
	return p.Status
}

func (n Node) GetName() string {
	return n.Name
}

func (n Node) GetStatus() string {
	return n.Status
}

func (n Node) GetIP() string {
	return n.IP
}

func printNode(n NodeResource) {
	fmt.Println(n.GetName())
	fmt.Println(n.GetStatus())
	fmt.Println(n.GetIP())
}

func printResource(r Resource) {
	fmt.Println("name: ", r.GetName())
	fmt.Println("Status: ", r.GetStatus())

	node, ok := r.(NodeResource)
	if ok {
		fmt.Println("IP:", node.GetIP())
	}
	//node = r.(NodeResource)
	//fmt.Println(node.GetName())
}

func checkResource(r Resource) {
	switch v := r.(type) {
	case Node:
		fmt.Println("Node:", v.Name)
	case *Node:
		fmt.Println("Node Pointer:", v.Name)
	case Pod:
		fmt.Println("Pod:", v.Name)
	default:
		fmt.Println("Unknown type: %T\n", v)
	}
}

func main() {
	pod := Pod{
		Name:   "nginx-xvfdh",
		Status: "Running",
	}
	node := Node{
		Name:   "zhengjieops-ms1",
		Status: "Ready",
		IP:     "192.168.255.101",
	}
	nodePointer := Node{
		Name:   "zhengjieops-ms1",
		Status: "Ready",
		IP:     "192.168.255.101",
	}

	fmt.Println("===== node =====")
	printNode(node)
	// printNode(pod)

	fmt.Println("===== node =====")
	printResource(node)
	fmt.Println("===== pod =====")
	printResource(pod)

	fmt.Println("===== checkResource node =====")
	checkResource(node)
	fmt.Println("===== checkResource *Node =====")
	checkResource(&nodePointer)
	fmt.Println("===== checkResource pod =====")
	checkResource(pod)
	fmt.Println("===== checkResource Unknown type =====")
	checkResource(&pod)
}
