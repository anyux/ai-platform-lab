package main

import (
	"fmt"
	"time"
)

func checkNode(){
	fmt.Println("Checking k8s Nodes .....")
}

func main(){
	go checkNode()

	time.Sleep(1 * time.Second)
}
