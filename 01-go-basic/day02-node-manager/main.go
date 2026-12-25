package main

import "fmt"

func main() {
    clusterNodes := []string {
       "zhengjieops-ms1",
       "zhengjieops-ms2",
       "zhengjieops-ms3",
       "zhengjieops-no1",
       "zhengjieops-no2",
       "zhengjieops-no3",
    }
    
    clusterRole := map[string]string {
       "zhengjieops-ms1": "control-plane",
       "zhengjieops-ms2": "control-plane",
       "zhengjieops-ms3": "control-plane",
       "zhengjieops-no1": "worker",
       "zhengjieops-no2": "worker",
       "zhengjieops-no3": "worker",
    }

   fmt.Println("===== Kubernetes Cluster =====")
   fmt.Println("print all nodesname and role")
   
   for _,clusterNode := range(clusterNodes) {
     fmt.Printf("%s -> %s\n",clusterNode,clusterRole[clusterNode])
    }
   
   fmt.Println("===== Add Node =====")
   no4_name :="zhengjieops-no4"
   no4_role :="worker"
   clusterNodes = append(clusterNodes,no4_name)
   clusterRole[no4_name]=no4_role
   fmt.Printf("Added: %s\n",clusterNodes[len(clusterNodes)-1])
   //for _,clusterNode := range(clusterNodes) {
   //  fmt.Printf("%s -> %s\n",clusterNode,clusterRole[clusterNode])
   // }

   
   fmt.Println("===== Delete Node =====")
   deleteIndex :=4
   deleteName := clusterNodes[deleteIndex]
   clusterNodes = append(clusterNodes[:deleteIndex], clusterNodes[deleteIndex+1:]...)
   //delete(clusterRole,deleteName)
   delete(clusterRole,clusterNodes[deleteIndex])
   

   fmt.Println("Deleted: ",deleteName)
   for _,clusterNode := range(clusterNodes) {
     fmt.Printf("%s -> %s\n",clusterNode,clusterRole[clusterNode])
    }

   fmt.Println("===== Node Summary =====")
   fmt.Println("Total Nodes: ",len(clusterNodes))

   controlPlaneCounts :=0
   wokerCounts :=0

   for i :=0; i<len(clusterNodes);i++ {
     if clusterRole[clusterNodes[i]] == "control-plane" {
        controlPlaneCounts++
     }else if clusterRole[clusterNodes[i]] == "worker" {
        wokerCounts++
     }
   }
   fmt.Println("Control Plane: ",controlPlaneCounts)
   fmt.Println("worker: ",wokerCounts)

   fmt.Println("===== Node Query =====")
   searchNode,ok :=clusterRole["zhengjieops-ms1"]
   if ok {
   fmt.Println("zhengjieops-ms1 -> ",searchNode)
   }else{
   fmt.Println("zhengjieops-ms1 not found")
   }

   fmt.Println("check node zhengjieops-no4 exists") 
   checkIndexNode4 :=-1
   for i :=0; i<len(clusterNodes);i++ {
       if clusterNodes[i] == "zhengjieops-no4" {
          checkIndexNode4 = i
          break
       }
   }
   if checkIndexNode4 != -1 {
   fmt.Println("zhengjieops-no4 exists: true")
   }else {
   fmt.Println("zhengjieops-no4 exists: false")
   }

}
