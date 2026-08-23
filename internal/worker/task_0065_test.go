package worker_test

import (
	"testing"
	"time"
	"github.com/VanceMichael/harborflow/internal/worker"
)

func TestHeartbeatExpiresAtBoundary(t *testing.T) {
	h := worker.NewHeartbeat()
	now := time.Now()
	h.Beat(now.Add(-time.Minute))
	if h.Healthy(now, time.Minute) { t.Fatal("expired heartbeat marked healthy") }
}
