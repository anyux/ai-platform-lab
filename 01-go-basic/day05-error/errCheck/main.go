package main

import (
	"fmt"
	"errors"
)

func checkStatus(status string) error {
	if status == "Ready" {
		return nil
	}
	return errors.New("invalid node status")
}

func main(){
	err := checkStatus("Ready")
	fmt.Println(err)

	err = checkStatus("abc")
	fmt.Println(err)
}
