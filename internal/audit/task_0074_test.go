package audit_test
import("testing";"github.com/VanceMichael/harborflow/internal/audit")
func TestAuditContractRejectsUnknownOutcome(t *testing.T){c:=audit.Contract{Action:"x",SubjectType:"run",SubjectID:"r",Outcome:"unknown",RequestID:"q"};if err:=c.Validate();err==nil{t.Fatal("unknown outcome accepted")}}