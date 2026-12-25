package main

import "fmt"

type Node struct {
	Name string
	IP string
	Role string
	Version string
	Status string
}

func main() {
	nodes := []Node {
          {
            Name: "zhengjieops-ms1",
	    IP: "192.168.255.101",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
          {
            Name: "zhengjieops-ms2",
	    IP: "192.168.255.102",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
          {
            Name: "zhengjieops-ms3",
	    IP: "192.168.255.103",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
          {
            Name: "zhengjieops-no1",
	    IP: "192.168.255.104",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
          {
            Name: "zhengjieops-no2",
	    IP: "192.168.255.105",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
          {
            Name: "zhengjieops-no3",
	    IP: "192.168.255.106",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
           },
   }

   fmt.Println("===== kubernetes info ====")

   for _,node := range(nodes) {
	   printNode(node)
   }

   controlPlaneCounts,workerCounts := nodeRoleCounts(nodes)
   fmt.Println("===== kubernetes summary info ====")
   fmt.Println("k8s total :", len(nodes))
   fmt.Println("Control Plane: ",controlPlaneCounts)
   fmt.Println("worker: ",workerCounts)



}

func printNode(node Node) {
	fmt.Println(node.Name)
	fmt.Println(node.IP)
	fmt.Println(node.Role)
	fmt.Println(node.Version)
	fmt.Println(node.Status)
}

func nodeRoleCounts(nodes []Node)(int, int) {
	controlPlaneCounts :=0
	workerCounts :=0
	for _,node := range(nodes){
		if node.Role == "control-plane" {
			controlPlaneCounts++
		}else if node.Role == "worker" {
			workerCounts++
		}
	}
	return controlPlaneCounts,workerCounts
}
