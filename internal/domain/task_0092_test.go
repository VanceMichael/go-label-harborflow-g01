package domain_test

import (
	"testing"
	"github.com/VanceMichael/harborflow/internal/domain"
)

func TestLabelsWithDifferentKeysAreNotEqual(t *testing.T) {
	a := domain.Labels{"agency":"hong-kong"}
	b := domain.Labels{"agency":"shenzhen"}
	if a.Equal(b) { t.Fatal("different labels reported equal") }
}
