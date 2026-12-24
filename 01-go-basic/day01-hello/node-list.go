package main

import "fmt"

func main() {

    nodes := []string{
     "zhengjieops-ms1",
     "zhengjieops-ms2",
     "zhengjieops-ms3",
     "zhengjieops-no1",
     "zhengjieops-no2",
     "zhengjieops-no3",
     }

	fmt.Println("=====print all nodes:======")
	for i :=0; i<len(nodes);i++ {
        fmt.Println(nodes[i])
    }
	fmt.Println("=====print nodesCount:======")
    fmt.Println(len(nodes))
	fmt.Println("=====add new node to nodes:======")
    nodes=append(nodes,"zhengjieops-no4")
	fmt.Println("=====print all nodes:======")
	for i :=0; i<len(nodes);i++ {
        fmt.Println(nodes[i])
    }
	fmt.Println("=====delete no4 node from nodes:======")
    nodes=nodes[:len(nodes)-1]
	fmt.Println("=====print all nodes:======")
	for i :=0; i<len(nodes);i++ {
        fmt.Println(nodes[i])
    }
	fmt.Println("=====delete 3th node from nodes:======")
    index3 := 3
    nodes=append(nodes[:index3],nodes[index3+1:]...)
	fmt.Println("=====print all nodes:======")
	for i :=0; i<len(nodes);i++ {
        fmt.Println(nodes[i])
    }

    
	fmt.Println("=====print nodes is nil:======")
    if nodes != nil {
       fmt.Println("nodes is not nil")
    }else{
       fmt.Println("nodes is  nil")
    }

    
	fmt.Println("=====print nodes is nil:======")
    if nodes != nil {
       fmt.Println("nodes is not nil")
       fmt.Printf("nodes count is %d \n",len(nodes))

    }else{
       fmt.Println("nodes is  nil")
    }
}
