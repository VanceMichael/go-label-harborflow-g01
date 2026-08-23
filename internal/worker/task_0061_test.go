package worker_test
import("testing";"time";"github.com/VanceMichael/harborflow/internal/domain";"github.com/VanceMichael/harborflow/internal/worker")
func TestRecoveryStopsAtMaxAttempts(t *testing.T){s:=worker.NewRecoveryState();s.Begin("run",time.Now());s.Begin("run",time.Now());if s.Retryable("run",2){t.Fatal("max attempt retried")};_ = domain.RunRunning}