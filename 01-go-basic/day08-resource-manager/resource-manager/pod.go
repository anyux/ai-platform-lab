package main

type Pod struct {
	Name   string
	Status string
	IP     string
}

func (p *Pod) GetName() string {
	return p.Name
}

func (p *Pod) GetStatus() string {
	return p.Status
}

func (p *Pod) SetStatus(status string) {
	p.Status = status
}

func (p *Pod) GetIP() string {
	return p.IP
}

var _ Resource = (*Pod)(nil)
var _ StatusResource = (*Pod)(nil)
