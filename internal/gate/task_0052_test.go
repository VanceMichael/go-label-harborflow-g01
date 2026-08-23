package gate_test
import("testing";"github.com/VanceMichael/harborflow/internal/gate")
func TestProtocolRejectsTwoStages(t *testing.T){if err:=(gate.Protocol{Stages:2,RequireDocument:true,RequireFace:true,RequireFingerprint:true}).Validate();err==nil{t.Fatal("two-stage protocol accepted")}}