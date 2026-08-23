package dispatch_test
import("testing";"github.com/VanceMichael/harborflow/internal/dispatch")
func TestRosterSortsLowestWorkloadFirst(t *testing.T){got:=dispatch.SortByWorkload([]dispatch.Workload{{ResponderID:"busy",Assignments:3},{ResponderID:"free",Assignments:0}});if got[0].ResponderID!="free"{t.Fatalf("first=%s",got[0].ResponderID)}}