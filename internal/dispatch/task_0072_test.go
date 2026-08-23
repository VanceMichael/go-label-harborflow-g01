package dispatch_test
import("testing";"github.com/VanceMichael/harborflow/internal/dispatch")
func TestBusyResponderIsNotEligible(t *testing.T){got:=dispatch.Eligible([]dispatch.RosterEntry{{ResponderID:"busy",Skills:[]string{"medical"},Active:true,CurrentAssignments:1}},"medical");if len(got)!=0{t.Fatal("busy responder eligible")}}