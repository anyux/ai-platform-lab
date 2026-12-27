package main

type Node struct {
	Name   string
	Status string
	IP     string
}

func (n *Node) GetName() string {
	return n.Name
}

func (n *Node) GetStatus() string {
	return n.Status
}

func (n *Node) SetStatus(status string) {
	n.Status = status
}

func (n *Node) GetIP() string {
	return n.IP
}

var _ Resource = (*Node)(nil)
var _ NodeResource = (*Node)(nil)
var _ StatusResource = (*Node)(nil)
