package main

import (
	"fmt"
)

type Node struct {
	Name string
	Status string
}

func main(){
	var node *Node
	var node2 Node

	fmt.Printf("%p\n",&node)
	fmt.Printf("%v\n",node)

	fmt.Printf("%p\n",&node2)
	fmt.Printf("%v\n",node2)

	fmt.Println( node== nil )
}
