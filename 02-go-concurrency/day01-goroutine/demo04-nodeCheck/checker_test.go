package main

import (
	"testing"
	"time"
)

func TestNodeCheck(t *testing.T) {
	tests := []struct {
		name string
		node Node
		want string
	}{
		{
			name: "ready node",
			node: Node{Name: "ms1", Role: "control-plane", Status: "Ready", Duration: 10 * time.Millisecond},
			want: "Ready",
		},
		{
			name: "not ready node",
			node: Node{Name: "ms2", Role: "control-plane", Status: "NotReady", Duration: 10 * time.Millisecond},
			want: "NotReady",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.node.nodeCheck()
			if got != tt.want {
				t.Errorf("nodeCheck() = %s, want %s", got, tt.want)
			}
		})
	}
}
