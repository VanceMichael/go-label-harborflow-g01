package audit_test
import("errors";"testing";"github.com/VanceMichael/harborflow/internal/audit";"github.com/VanceMichael/harborflow/internal/domain")
func TestAuditPolicyRejectsUnknownAction(t *testing.T){if err:=audit.DefaultPolicy().Validate("unknown", "request");!errors.Is(err,domain.ErrUnauthorized){t.Fatalf("unknown action accepted: %v",err)}}