package coverage_test

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/coverage"
)

func TestGapOperationsCountsEachOperationOnce(t *testing.T) {
	q := &coverage.QualityReport{
		NeverExercised:       []string{"GET /never"},
		HappyPathOnly:        []string{"GET /a"},
		SecuredNeverAuthed:   []string{"GET /a", "POST /b"},
		ErrorsNeverTriggered: []coverage.ErrorGap{{Operation: "GET /a", Missing: []int{404}}},
	}
	if got := q.GapOperations(); got != 3 {
		t.Errorf("got %d, want 3: GET /never, GET /a and POST /b", got)
	}
	if got := (&coverage.QualityReport{}).GapOperations(); got != 0 {
		t.Errorf("empty: %d", got)
	}
}
