package main

import (
	"errors"
	"fmt"
)
var ErrNodeNotFound = errors.New("node not found")

func findNode(name string) error {
	if name == ""{
		return ErrNodeNotFound
	}

	if name != "ms1" {
		return ErrNodeNotFound
	}
	return nil
}

func updateNode(name string) error {
	err := findNode(name)

	if err != nil {
		return fmt.Errorf("update node %s: %w", name,err)
	}
	return nil
}

func main() {
	err1 := fmt.Errorf(
		"update failed: %v",
		ErrNodeNotFound,
	)
	err2 := fmt.Errorf(
		"update failed: %w",
		ErrNodeNotFound,
	)
	fmt.Println("err1:", errors.Is(err1,ErrNodeNotFound))
	fmt.Println("err2:", errors.Is(err2,ErrNodeNotFound))

	err := updateNode("ms2")

	fmt.Println("update:", err)
	fmt.Println("is NodeNotFound:", errors.Is(err, ErrNodeNotFound))
}
