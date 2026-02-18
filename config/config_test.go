package config

import (
	"testing"
)

func TestNewConfig(t *testing.T) {
	t.Setenv("GRPC_PORT", "50051")
	t.Setenv("GRPC_GATEWAY_PORT", "8080")

	cfg, err := New()
	if err != nil {
		t.Fatalf("Failed to create config: %v", err)
	}

	if cfg.GRPC.Port != "50051" {
		t.Errorf("Expected GRPC_PORT to be '50051', got '%s'", cfg.GRPC.Port)
	}

	if cfg.GRPC.GatewayPort != "8080" {
		t.Errorf("Expected GRPC_GATEWAY_PORT to be '8080', got '%s'", cfg.GRPC.GatewayPort)
	}
}
