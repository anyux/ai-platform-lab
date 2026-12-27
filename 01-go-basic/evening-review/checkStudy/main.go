package main

import (
	"fmt"
	"errors"
)

type Resource interface {
	GetName() string
	GetStatus() string
}
type NodeResource interface {
	Resource
	GetIP() string
}

type Node struct {
	Name string
	IP string
	Status string
}

type

