package risk_test
import("testing";"github.com/VanceMichael/harborflow/internal/risk")
func TestBlockedInstitutionIsHeld(t *testing.T){s,_,err:=(risk.Policy{BlockedInstitutions:map[string]bool{"blocked":true}}).Evaluate("blocked",1);if err!=nil||s!="held"{t.Fatalf("state=%s err=%v",s,err)}}