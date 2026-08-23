package identity_test
import("testing";"github.com/VanceMichael/harborflow/internal/domain";"github.com/VanceMichael/harborflow/internal/identity")
func TestInactiveInspectorCannotAudit(t *testing.T){if identity.NewSessionOps(nil).UserCanAudit(domain.User{Role:domain.RoleInspector,Active:false}){t.Fatal("inactive inspector can audit")}}