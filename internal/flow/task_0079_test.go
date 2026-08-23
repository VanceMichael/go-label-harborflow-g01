package flow_test
import("testing";"github.com/VanceMichael/harborflow/internal/domain";"github.com/VanceMichael/harborflow/internal/flow")
func TestTransitionLogRejectsUnscopedEvent(t *testing.T){if err:=flow.NewTransitionLog().Append(domain.OperationalEvent{Type:domain.EventWaveReleased});err==nil{t.Fatal("unscoped event accepted")}}