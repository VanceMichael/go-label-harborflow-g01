package outbox_test
import("testing";"github.com/VanceMichael/harborflow/internal/domain";"github.com/VanceMichael/harborflow/internal/outbox")
func TestRetryLimitIsExclusive(t *testing.T){m:=domain.OutboxMessage{State:"pending",Attempts:3};if outbox.CanRetry(m,3){t.Fatal("max attempts retried")}}