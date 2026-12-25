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
    ms1 := Node{
	    Name: "zhengjieops-ms1",
	    IP: "192.168.255.101",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
    }
    ms2 := Node{
	    Name: "zhengjieops-ms2",
	    IP: "192.168.255.102",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
    }
    ms3 := Node{
	    Name: "zhengjieops-ms3",
	    IP: "192.168.255.103",
	    Role: "control-plane",
	    Version: "v1.35.4",
	    Status: "Ready",
    }
    no1 := Node{
	    Name: "zhengjieops-no1",
	    IP: "192.168.255.104",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
    }
    no2 := Node{
	    Name: "zhengjieops-no2",
	    IP: "192.168.255.105",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
    }
    no3 := Node{
	    Name: "zhengjieops-no3",
	    IP: "192.168.255.106",
	    Role: "worker",
	    Version: "v1.35.4",
	    Status: "Ready",
    }

    nodes := []Node{
	    ms1,
	    ms2,
	    ms3,
	    no1,
	    no2,
	    no3,
    }

   for _,node := range(nodes) {
	   fmt.Println("Name:",node.Name)
	   fmt.Println("IP:",node.IP)
	   fmt.Println("Role:",node.Role)
	   fmt.Println("Version:",node.Version)
	   fmt.Println("Status:",node.Status)
   }

   controlCounts :=0
   workerCounts :=0

   for _,node := range(nodes) {
	   if node.Role == "control-plane" {
		   controlCounts++
	   }else if node.Role == "worker" {
		   workerCounts++
	   }
   }

   fmt.Println("====== Kubenetes summary info =====")
   fmt.Println("control plane counts:",controlCounts)
   fmt.Println("worker counts:",workerCounts)

}
