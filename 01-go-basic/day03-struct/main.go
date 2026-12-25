package main

import "fmt"

// define Kubernetes Node struct
type Node struct {
    Name string
    IP string
    Role string
    Version string
    Status string
}

func main() {
    node1 := Node {
        Name: "zhengjieops-ms1",
	IP: "192.168.255.101",
	Role: "control-plane",
	Version: "v1.35.4",
	Status: "Ready",
       }
    fmt.Println("===== Kubernetes Node ======")


    fmt.Println("Name:",node1.Name)
    fmt.Println("IP:",node1.IP)
    fmt.Println("Role:",node1.Role)
    fmt.Println("Version:",node1.Version)
    fmt.Println("Status:",node1.Status)
}

