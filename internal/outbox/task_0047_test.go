package outbox_test
import("errors";"testing";"github.com/VanceMichael/harborflow/internal/domain";"github.com/VanceMichael/harborflow/internal/outbox")
func TestDeliveryLedgerRejectsChangedResponse(t *testing.T){l:=outbox.NewLedger();if err:=l.Record("k","one");err!=nil{t.Fatal(err)};if err:=l.Record("k","two");!errors.Is(err,domain.ErrConflict){t.Fatalf("changed response accepted: %v",err)}}