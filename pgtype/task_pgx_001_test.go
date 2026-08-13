package pgtype_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// TestTaskPGX01 replicates the Rows.Scan plan-caching scenario: a scan plan for a
// column is built on a non-nil **T destination and later reused for a nil **T
// destination of the same type. The reused plan must return an error, not panic.
func TestTaskPGX01ScanPlanReuseWithNilDest(t *testing.T) {
	m := pgtype.NewMap()

	s := "hello"
	ps := &s

	// Rows.Scan builds and caches scan plans on the first row, then reuses them for
	// later rows keyed by destination type. Simulate that: build the plan with a
	// non-nil **string destination.
	plan := m.PlanScan(pgtype.TextOID, pgtype.TextFormatCode, &ps)
	if plan == nil {
		t.Fatal("PlanScan returned nil plan for **string")
	}

	// First row: scanning into a non-nil **T destination must succeed.
	if err := plan.Scan([]byte("hello"), &ps); err != nil {
		t.Fatalf("expected successful scan into non-nil **string, got: %v", err)
	}
	if *ps != "hello" {
		t.Fatalf("expected *ps == \"hello\", got %q", *ps)
	}

	// Later row: the same cached plan is reused for a nil **T destination of the
	// same type. This must return an error instead of panicking.
	var nilDst **string
	if err := plan.Scan([]byte("hello"), nilDst); err == nil {
		t.Fatal("expected an error scanning into nil **string with a reused plan")
	}
}
