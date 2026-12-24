package main

import "fmt"

func main() {
  var clusterName string = "zhengjie-k8s"
  
  var nodeCount int = 6

  var kubernetesVersion string = "v1.35.4"

  var healthy bool = true

  workerCount :=3
 
  controlPlaneCount := nodeCount - workerCount 
  

  fmt.Println("Cluster:", clusterName)
  fmt.Println("Nodes: ", nodeCount)
  fmt.Println("Version:", kubernetesVersion)
  fmt.Println("healthy:", healthy)
  fmt.Println("masters: ",controlPlaneCount)
  fmt.Println("workers: ",workerCount)
}
