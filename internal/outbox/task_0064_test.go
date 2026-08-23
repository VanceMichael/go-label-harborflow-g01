package outbox_test

import (
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
	"github.com/VanceMichael/harborflow/internal/outbox"
)

func TestPendingOutboxIsNotTerminal(t *testing.T) {
	if outbox.IsTerminal(domain.OutboxMessage{State: "pending"}) { t.Fatal("pending message marked terminal") }
}
