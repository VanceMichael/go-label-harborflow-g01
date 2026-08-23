package vehicle_test

import (
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
	"github.com/VanceMichael/harborflow/internal/vehicle"
)

func TestAssessingVehicleRemainsHeld(t *testing.T) {
	decision := vehicle.AdmissionFor(domain.VehicleAssessing)
	if decision.Decision != "hold" { t.Fatalf("decision=%s", decision.Decision) }
}
