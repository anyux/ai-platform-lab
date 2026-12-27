package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestDeleteResource(t *testing.T) {
	rm := &ResourceManager{
		Resources: []Resource{
			&Node{Name: "node-1", IP: "10.0.0.1", Status: "Ready"},
			&Node{Name: "node-2", IP: "10.0.0.1", Status: "NotReady"},
			&Pod{Name: "pod-1", Status: "Running"},
			&Pod{Name: "pod-2", Status: "Running"},
		},
	}
	deleteList := []string{
		"node-1",
		"pod-1",
		"",
		"'",
		"123",
	}
	for i, _ := range deleteList {

		err := rm.DeleteResource(deleteList[i])
		if errors.Is(err, ErrResourceNotFound) {
			fmt.Printf("删除 %T 失败: %v\n", deleteList[i], err)
		}

	}
	if len(rm.Resources) != 2 {
		t.Fatalf("only 2 Resource, %d Resource", len(rm.Resources))
	}
	if rm.Resources[0].GetName() != "node-2" {
		t.Errorf(" node-2, only is %s", rm.Resources[0].GetName())
	}
	if rm.Resources[1].GetName() != "pod-2" {
		t.Errorf(" pod-2, only is %s", rm.Resources[1].GetName())
	}
	rm.ListResources()
	fmt.Printf("Total resources: %d\n", rm.CountResources())

}
