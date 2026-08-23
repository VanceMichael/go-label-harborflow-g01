package capacity_test
import("testing";"github.com/VanceMichael/harborflow/internal/capacity")
func TestExactCapacityIsNotExceeded(t *testing.T){f:=capacity.Forecast{WindowMinutes:1,ExpectedPassengers:1,Gates:1,ServiceSeconds:60};if f.PeakExceeded(){t.Fatal("exact capacity marked exceeded")}}