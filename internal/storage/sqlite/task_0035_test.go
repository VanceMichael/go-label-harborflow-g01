package sqlite_test

import (
	"context"
	"database/sql"
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
	"github.com/VanceMichael/harborflow/internal/testsupport"
)

func TestDuplicateGateStageIsRejected(t *testing.T) {
	f := testsupport.New(t)
	p := f.Passenger("D")
	g := f.Gate(1)
	x := domain.GateScan{ID: "first", PassengerID: p.ID, GateID: g.ID, Stage: 1, State: domain.ScanPending, Version: 1, CreatedAt: f.Now}
	f.Tx(func(ctx context.Context, tx *sql.Tx) { if err := f.Store.InsertScan(ctx, tx, x); err != nil { f.T.Fatal(err) } })
	err := f.Store.WithTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error { return f.Store.InsertScan(ctx, tx, domain.GateScan{ID: "second", PassengerID: p.ID, GateID: g.ID, Stage: 1, State: domain.ScanPending, Version: 1, CreatedAt: f.Now}) })
	if err == nil { t.Fatal("duplicate stage silently ignored") }
}
