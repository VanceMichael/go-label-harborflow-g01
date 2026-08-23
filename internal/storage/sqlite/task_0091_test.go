package sqlite_test

import (
	"context"
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
	"github.com/VanceMichael/harborflow/internal/testsupport"
)

func TestPassengerStateCountsKeepStatesSeparate(t *testing.T) {
	f := testsupport.New(t)
	p := f.Passenger("D")
	q := f.Passenger("E")
	f.Store.DB.Exec("UPDATE passengers SET state=? WHERE id=?", domain.PassengerCleared, p.ID)
	f.Store.DB.Exec("UPDATE passengers SET state=? WHERE id=?", domain.PassengerHeld, q.ID)
	counts := f.Store.PassengerStateCounts(context.Background(), f.Port.ID)
	if len(counts) < 2 { t.Fatalf("counts=%v", counts) }
}
