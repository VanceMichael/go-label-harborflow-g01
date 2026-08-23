package flow_test
import("testing";"github.com/VanceMichael/harborflow/internal/flow";"github.com/VanceMichael/harborflow/internal/domain")
func TestLifecycleRejectsStaleVersion(t *testing.T){if err:=(flow.Lifecycle{State:domain.RunRunning,Version:3}).AssertVersion(2);err==nil{t.Fatal("stale version accepted")}}