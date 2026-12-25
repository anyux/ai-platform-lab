package main

import (
	"fmt"
)

func validateNodeStatus(status string) error{
	if status == "Ready" || status == "NotReady" || status == "Unknown" {
		return nil
	}
	return fmt.Errorf("invalid node status: %q",status)
}

func main(){
	ready,notReady,unknown,abc,space :=
		"Ready",
		"NotReady",
		"Unknown",
		"abc",
		""
	
	error := validateNodeStatus(ready)
	fmt.Printf("Ready validateNodeStatus: %v\n",error)

	error = validateNodeStatus(notReady)
	fmt.Printf("NotReady validateNodeStatus: %v\n",error)

	error = validateNodeStatus(unknown)
	fmt.Printf("Unknown validateNodeStatus: %v\n",error)

	error = validateNodeStatus(abc)
	fmt.Printf("abc validateNodeStatus: %v\n",error)

	error = validateNodeStatus(space)
	fmt.Printf("space validateNodeStatus: %v\n",error)
}


