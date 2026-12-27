package main

import (
	"fmt"
)

func main() {

	nodes := []Node{
		{Name: "ms1", Status: "Ready", IP: "192.168.255.101"},
		{Name: "ms2", Status: "NotReady", IP: "192.168.255.102"},
		{Name: "ms20", Status: "NotReady", IP: "192.168.255.122"},
		{Name: "ms20", Status: "NotReady", IP: "192.168.255.132"},
	}
	pods := []Pod{
		{Name: "nginx-vxdfh", Status: "Running"},
		{Name: "nginx-3xapk", Status: "Pending"},
		{Name: "nginx-4xapk", Status: "Running"},
		{Name: "nginx-5xapk", Status: "Pending"},
	}

	rm := ResourceManager{}

	fmt.Println("rm ====>", rm)

	fmt.Println("============ init Add nodes ===============")
	for i, _ := range nodes {
		err := rm.AddResource(&nodes[i])
		if err != nil {
			fmt.Println(err)
		}
	}
	fourPrintln()

	fmt.Println("============ init Add pods ===============")
	for i, _ := range pods {
		err := rm.AddResource(&pods[i])
		if err != nil {
			fmt.Println(err)
		}
	}
	fourPrintln()

	fmt.Println("============ errNode Add ===============")
	errNode := Node{Name: "ms1", Status: "Ready", IP: "192.168.255.101"}
	err := rm.AddResource(&errNode)
	if err != nil {
		fmt.Println(err)
	}
	//if errors.Is(ok, ErrResourceAlreadyExists) {
	//	fmt.Println("errorNode", errNode, ok)
	//} else {
	//	fmt.Println("errNode", errNode, " Add successfully")
	//}
	fourPrintln()

	fmt.Println("============ errNode Add ===============")
	errPod := Pod{Name: "nginx-3xapk", Status: "Pending"}
	err = rm.AddResource(&errPod)
	if err != nil {
		fmt.Println(err)
	}
	//if errors.Is(ok, ErrResourceAlreadyExists) {
	//	fmt.Println("errorPod", errPod, ok)
	//} else {
	//	fmt.Println("errPod", errPod, " Add successfully")
	//}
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
	err = rm.AddResource(&addNode)
	if err != nil {
		fmt.Println(err)
	}

	fourPrintln()

	fmt.Println("===== Before Resource List =====")
	rm.ListResources()
	fourPrintln()

	fmt.Println("===== Before Resource List checkGetIP=====")
	for i, _ := range rm.Resources {
		fmt.Println(checkGetIP(rm.Resources[i]))
	}

	fourPrintln()

	var r Resource
	err = rm.AddResource(r)
	if err != nil {
		fmt.Println(err)
	}
	var n *Node
	r = n
	err = rm.AddResource(r)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("===== Delete first Resource List ms1 =====")
	deleteNames := []string{
		"ms1",
		"ms1",
		"ms3",
		"nginx-vxdfh",
		"nginx-vxdfh",
		"",
	}
	for _, deleteName := range deleteNames {
		err = rm.DeleteResource(deleteName)
		if err != nil {
			fmt.Printf("delete name is :%q,%s\n", deleteName, err)
		}
	}
	fmt.Println("===== Delete Before Resource List =====")
	rm.ListResources()
	fmt.Printf("Total resources: %d\n", rm.CountResources())
	fourPrintln()

	updateNodes := []Node{
		{Name: "ms1", Status: "NotReady"},
		{Name: "ms2", Status: "Ready"},
		{Name: "ms5", Status: "NotReady"},
		{Name: "ms5", Status: ""},
		{Name: "", Status: "NotReady"},
		{Name: "", Status: ""},
	}
	updatePods := []Pod{
		{Name: "nginx-vxdfh", Status: "running"},
		{Name: "nginx-4xapk", Status: "Running"},
		{Name: "", Status: ""},
		{Name: "nginx-4xapk", Status: ""},
		{Name: "", Status: "Running"},
		{Name: "nginx-4xapk", Status: "Running"},
	}
	for _, updatePod := range updatePods {
		err = rm.UpdateResourceStatus(updatePod.Name, updatePod.Status)
		if err != nil {
			fmt.Printf("update name is :%q,%s\n", updatePod.Name, err)
		}
	}
	for _, updateNode := range updateNodes {
		err = rm.UpdateResourceStatus(updateNode.Name, updateNode.Status)
		if err != nil {
			fmt.Printf("update name is :%q,%s\n", updateNode.Name, err)
		}
	}
	fmt.Println("===== Update Before Resource List =====")
	rm.ListResources()
	fmt.Printf("Total resources: %d\n", rm.CountResources())
	fourPrintln()

}
