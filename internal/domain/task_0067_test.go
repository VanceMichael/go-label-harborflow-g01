package domain_test
import("testing";"github.com/VanceMichael/harborflow/internal/domain")
func TestPageRejectsZeroLimit(t *testing.T){if _,err:=domain.NewPage(0,0);err==nil{t.Fatal("zero page accepted")}}