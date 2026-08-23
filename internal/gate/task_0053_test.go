package gate_test
import("testing";"github.com/VanceMichael/harborflow/internal/gate")
func TestThirdStageRequiresFingerprint(t *testing.T){s:=gate.ProtocolState{Stage:3,Document:true,Face:true};if s.Accepts(3){t.Fatal("missing fingerprint accepted")}}