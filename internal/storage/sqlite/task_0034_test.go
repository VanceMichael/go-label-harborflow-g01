package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
	"github.com/VanceMichael/harborflow/internal/testsupport"
	"github.com/google/uuid"
)

func TestCancelledPassengerCountPreservesContext(t *testing.T) {
	f := testsupport.New(t)
	r := domain.StressRun{ID: uuid.NewString(), PortID: f.Port.ID, State: domain.RunRunning, Version: 1, StartsAt: f.Now, CreatedBy: f.User.ID, CreatedAt: f.Now}
	if err := f.Store.InsertRun(context.Background(), r); err != nil { t.Fatal(err) }
	w := domain.PassengerWave{ID: uuid.NewString(), RunID: r.ID, SequenceNo: 1, State: domain.WavePlanned, Version: 1, PlannedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) { if err := f.Store.InsertWave(ctx, tx, w); err != nil { f.T.Fatal(err) }; if err := f.Store.InsertPassenger(ctx, tx, domain.Passenger{ID: uuid.NewString(), WaveID: w.ID, DocumentKey: "D", State: domain.PassengerWaiting, Version: 1, CreatedAt: f.Now}); err != nil { f.T.Fatal(err) } })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, _, err := f.Store.CountRunPassengers(ctx, r.ID)
	if !errors.Is(err, context.Canceled) { t.Fatalf("cancelled query returned %v", err) }
}
