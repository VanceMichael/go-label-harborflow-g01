package config_test
import("testing";"time";"github.com/VanceMichael/harborflow/internal/config")
func TestConfigRejectsZeroPort(t *testing.T){c:=config.Config{Port:0,DatabasePath:"db",BusinessZone:time.UTC,SessionTTL:time.Hour,ShutdownGrace:time.Second};if err:=c.Validate();err==nil{t.Fatal("zero port accepted")}}