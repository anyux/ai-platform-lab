package main

import (
	"fmt"
	"errors"
)

type Node struct {
	Name string
	Status string
}

var ErrNodeNotFound = errors.New("node not found")

func findNode(name string) error {
     if name == "" {
	     return ErrNodeNotFound
     }
     if name == "ms1" {
	     return nil
     }
     if name != "ms2" && name != "ms3" {
	     return ErrNodeNotFound
     }
     return nil
}

func validateNodeName(name string) error {
     if name == "" {
	     return ErrNodeNotFound
     }
     for _,char := range name {
	     if char == ' ' {
		     return fmt.Errorf("name has space: %q",name)
	     }
     }
     return nil
}

func deleteNode(name string) error {
	err := findNode(name)
	if err != nil {

		if errors.Is(err,ErrNodeNotFound) {
			return fmt.Errorf("delete node %q: %w",name,err)
		}
		return err
	}
	return nil
}

func main(){
	node := []Node {
		{
			Name: "ms1",
			Status: "Ready",
		},
		{
			Name: "ms2",
			Status: "Ready",
		},
		{
			Name: "ms3",
			Status: "Ready",
		},
	}
	fmt.Printf("%#v\n",node)
	
	fmt.Println(findNode("ms1"))
	fmt.Println(findNode("ms2"))
	fmt.Println(findNode("ms3"))
	fmt.Println(findNode("ms4"))
	fmt.Println(findNode(""))

	fmt.Println(validateNodeName(""))
	fmt.Println(validateNodeName("a b c "))

	testNodes := [] string{
		"ms1",
		"ms2",
		"ms3",
		"ms4",
		"ms5",
	}

	for _,name :=range testNodes {
			fmt.Println()
		fmt.Println("==== delete node ",name,"======")
		err := deleteNode(name)
		if err == nil {
			fmt.Printf("%s: delete operate successfuly\n",name)
		}else {
			fmt.Println(err)
		}
			fmt.Println()

	}

}
