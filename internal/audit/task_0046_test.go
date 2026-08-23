package audit_test
import("testing";"github.com/VanceMichael/harborflow/internal/audit")
func TestAuditRedactsSensitiveFields(t *testing.T){m:=audit.Redact(map[string]string{"token":"secret","action":"ok"});if m["token"]!="[redacted]"||m["action"]!="ok"{t.Fatalf("%v",m)}}