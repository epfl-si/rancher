package main

import "testing"

func TestAgentRole(t *testing.T) {
	tests := []struct {
		name         string
		role         string
		cluster      string
		preBootstrap string
		want         string
	}{
		{"cluster agent defaults to controllers", "", "true", "", "controllers"},
		{"node agent defaults to both", "", "false", "", "both"},
		{"pre-bootstrap defaults to both", "", "true", "true", "both"},
		{"explicit tunnel wins", "tunnel", "true", "", "tunnel"},
		{"explicit controllers wins", "controllers", "true", "", "controllers"},
		{"explicit both beats pre-bootstrap", "both", "true", "true", "both"},
		{"explicit both beats node default", "both", "false", "", "both"},
		{"role value is case-insensitive", "TUNNEL", "true", "", "tunnel"},
		{"role value is trimmed", " tunnel ", "true", "", "tunnel"},
		{"invalid value falls back to cluster default", "banana", "true", "", "controllers"},
		{"invalid value falls back to node default", "banana", "false", "", "both"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CATTLE_AGENT_ROLE", tt.role)
			t.Setenv("CATTLE_CLUSTER", tt.cluster)
			t.Setenv("CATTLE_PREBOOTSTRAP", tt.preBootstrap)
			if got := agentRole(); got != tt.want {
				t.Fatalf("agentRole() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsClusterAgent(t *testing.T) {
	tests := []struct {
		name    string
		cluster string
		want    bool
	}{
		{"cluster agent", "true", true},
		{"node agent", "false", false},
		{"unset", "", false},
		{"case-insensitive", "TRUE", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CATTLE_CLUSTER", tt.cluster)
			if got := isClusterAgent(); got != tt.want {
				t.Fatalf("isClusterAgent() = %v, want %v", got, tt.want)
			}
		})
	}
}
