package main

type Resource interface {
	GetName() string
	GetStatus() string
}

type StatusResource interface {
	Resource
	SetStatus(status string)
}

type NodeResource interface {
	Resource
	GetIP() string
}
