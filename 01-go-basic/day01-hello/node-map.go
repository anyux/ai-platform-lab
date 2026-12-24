package main

import "fmt"

func main() {

  nodeRole := map[string]string {
     "ms1": "control-plane",
     "ms2": "control-plane",
     "ms3": "control-plane",
     "no1": "worker",
     "no2": "worker",
     "no3": "worker",
    }
  
 fmt.Println("search ms1")
 fmt.Println(nodeRole["ms1"])

 fmt.Println("add nodes no4 ---> worker")
 nodeRole["no4"]="worker"
 fmt.Println(nodeRole["no4"])

 fmt.Println("delete nodes no4 ---> worker")
 delete(nodeRole,"no4")

   
 fmt.Println("print all nodes")
 for node,key := range(nodeRole) {
	fmt.Println(node,key)
 }
 
 fmt.Println("check no5 exists nodes")
 no5,ok := nodeRole["no5"]
 if ok {
  fmt.Printf("no5 is exists\n",no5)
 }else {
  fmt.Println("no5 is not exists")
 }


}
