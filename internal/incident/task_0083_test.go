package incident_test
import("testing";"github.com/VanceMichael/harborflow/internal/incident")
func TestMedicalIncidentRequiresMedicalResponder(t *testing.T){if !incident.NewQueryService(nil).RequiresMedical("passenger unwell"){t.Fatal("medical incident not flagged")}}