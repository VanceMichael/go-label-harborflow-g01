package capacity_test
import("testing";"github.com/VanceMichael/harborflow/internal/capacity")
func TestVehicleLimitIsEnforced(t *testing.T){l:=capacity.Limits{MaxPassengers:10,MaxVehicles:2,MaxOpenIncidents:1};if l.Allows(capacity.Usage{Passengers:1,Vehicles:3,OpenIncidents:0}){t.Fatal("vehicle overflow allowed")}}