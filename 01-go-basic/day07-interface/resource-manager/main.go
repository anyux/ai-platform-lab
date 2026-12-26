package main

import (
	"errors"
	"fmt"
)

var ErrResourceNotFound = errors.New("resource not found")

var ErrResourceAlreadyExists = errors.New("resource already exists")

type Resource interface {
	GetName() string
	GetStatus() string
}

type NodeResource interface {
	Resource
	GetIP() string
}

type ResourceManager struct {
	Resources []Resource
}

type Node struct {
	Name   string
	Status string
	IP     string
}

type Pod struct {
	Name   string
	Status string
}

func (n *Node) GetName() string {
	return n.Name
}

func (n *Node) GetStatus() string {
	return n.Status
}

func (n *Node) GetIP() string {
	return n.IP
}

func checkGetIP(r Resource) string {
	switch v := r.(type) {
	case *Node:
		return v.GetIP()
	case *Pod:
		return "pod hasn't IP"
	default:
		return "unkown struct type"
	}
}

func (p *Pod) GetName() string {
	return p.Name
}

func (p *Pod) GetStatus() string {
	return p.Status
}

func (rm *ResourceManager) AddResource(r Resource) error {
	if r == nil {
		return fmt.Errorf("Resource is %w", ErrResourceNotFound)
	}
	//testNodes := []string{
	// 	"ms1",
	// 	"ms5",}
	//fmt.Printf("AddResource ===== print r Resources ======: %T\n",r)
	fmt.Printf("AddResource ===== print r Resources ======: %v\n", r)
	fmt.Printf("AddResource ===== print r Resources ======: %v\n", r.GetName())
	findResult, err := rm.FindResource(r.GetName())
	fmt.Println("AddResource ==== findResult: ====> ", findResult)
	fmt.Println("err: =====> ", err)
	if err == nil {
		return ErrResourceAlreadyExists
	}
	rm.Resources = append(rm.Resources, r)
	fmt.Printf("AddResource ===== print rm *ResourceManager append  ======: %v\n", r.GetName())

	return nil
}

func (rm *ResourceManager) ListResources() {
	//fmt.Printf("%T\n",rm)
	//fmt.Printf("%v\n",rm)
	//fmt.Printf("%v\n",rm.Resources)
	//fmt.Printf("%T\n",rm.Resources)
	//tmp := rm.Resources[0]
	//fmt.Println(tmp)
	for i, _ := range rm.Resources {
		switch v := rm.Resources[i].(type) {
		case *Node:
			fmt.Printf("%s:%s, %s, %s\n", "Node", v.Name, v.Status, v.IP)
		case *Pod:
			fmt.Printf("%s:%s, %s\n", "Pod", v.Name, v.Status)
		default:
			fmt.Errorf("Unknown", ErrResourceNotFound)
		}
	}

}

func (rm ResourceManager) FindResource(name string) (Resource, error) {
	if name == "" {
		return nil, ErrResourceNotFound
	}

	for i, _ := range rm.Resources {
		//fmt.Println("FindResource === print i====",i)
		//fmt.Println("FindResource === print rm.Resources[i]====",rm.Resources[i])
		fmt.Println("FindResource === print rm.Resources[i]====", rm.Resources[i])
		if rm.Resources[i].GetName() != name {
			continue
		}
		if rm.Resources[i].GetName() == name {
			return rm.Resources[i], nil
		}
		return nil, ErrResourceNotFound
	}
	return nil, ErrResourceNotFound
}

func (rm *ResourceManager) CountResources() int {
	return len(rm.Resources)
}

func fourPrintln() {
	for i := 0; i < 4; i++ {
		fmt.Println()
	}
}

func main() {

	nodes := []Node{
		{Name: "ms1", Status: "Ready", IP: "192.168.255.101"},
		{Name: "ms2", Status: "NotReady", IP: "192.168.255.102"},
	}
	pods := []Pod{
		{Name: "nginx-vxdfh", Status: "Running"},
		{Name: "nginx-3xapk", Status: "Pending"},
	}

	rm := ResourceManager{}

	fmt.Println("rm ====>", rm)

	fmt.Println("============ init Add nodes ===============")
	for i, _ := range nodes {
		rm.AddResource(&nodes[i])
	}
	fourPrintln()

	fmt.Println("============ init Add pods ===============")
	for i, _ := range pods {
		rm.AddResource(&pods[i])
	}
	fourPrintln()

	fmt.Println("============ errNode Add ===============")
	errNode := Node{Name: "ms1", Status: "Ready", IP: "192.168.255.101"}
	ok := rm.AddResource(&errNode)
	if errors.Is(ok, ErrResourceAlreadyExists) {
		fmt.Println("errorNode", errNode, ok)
	} else {
		fmt.Println("errNode", errNode, " Add successfully")
	}
	fourPrintln()

	fmt.Println("============ errNode Add ===============")
	errPod := Pod{Name: "nginx-3xapk", Status: "Pending"}
	ok = rm.AddResource(&errPod)
	if errors.Is(ok, ErrResourceAlreadyExists) {
		fmt.Println("errorPod", errPod, ok)
	} else {
		fmt.Println("errPod", errPod, " Add successfully")
	}
	fourPrintln()

	fmt.Println("===== Resource List =====")
	rm.ListResources()
	fourPrintln()

	fmt.Printf("Total resources: %d\n", rm.CountResources())

	fmt.Println("===== Find Resource =====")
	testNodes := []string{
		"ms1",
		"ms5"}

	for _, testNode := range testNodes {
		findResult, err := rm.FindResource(testNode)
		if err == nil {
			fmt.Println(findResult.GetName(), findResult.GetStatus())
		} else {
			fmt.Println(fmt.Errorf("%s %v\n", testNode, ErrResourceNotFound))
		}
	}
	fourPrintln()

	fmt.Println("===== Add Resource =====")
	addNode := Node{
		Name:   "zhengjieops-ms3",
		Status: "Ready",
		IP:     "192.168.255.103",
	}
	rm.AddResource(&addNode)

	fourPrintln()

	fmt.Println("===== Before Resource List =====")
	rm.ListResources()
	fourPrintln()

	fmt.Println("===== Before Resource List checkGetIP=====")
	for i, _ := range rm.Resources {
		fmt.Println(checkGetIP(rm.Resources[i]))
	}

	fourPrintln()

}
