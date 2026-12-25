package main

import (
	"errors"
	"fmt"
)

func validateNodeName(name string) error {
	if name == "zhengjieops-ms1" || name == "zhengjieops-no1" {
		return nil
	}
	return errors.New("error")
}

func main() {
	err := validateNodeName("zhengjieops-ms1")
	fmt.Printf("zhengjieops-ms1: %v\n",err)

	err = validateNodeName("zhengjieops-no1")
	fmt.Printf("zhengjieops-no1: %v\n",err)

	err = validateNodeName(" ")
	fmt.Printf("space string: %s\n",err)

	err = validateNodeName("")
	fmt.Printf("nil string: %s\n",err)

}
