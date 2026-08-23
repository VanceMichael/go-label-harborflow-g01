package config_test

import (
	"testing"
	"github.com/VanceMichael/harborflow/internal/config"
)

func TestConfigAddressUsesConfiguredBindAddress(t *testing.T) {
	if got := (config.Config{Port: 8080}).Address(); got != ":8080" { t.Fatalf("address=%s", got) }
}
