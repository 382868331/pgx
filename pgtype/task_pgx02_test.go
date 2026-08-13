package pgtype_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// TestTaskPGX02TryPointerPointerScanPlanNil reproduces a panic when the
// exported TryPointerPointerScanPlan is called directly with a nil target.
// reflect.TypeOf(nil) returns a nil reflect.Type, so calling Kind on it
// panics. The function must return (nil, nil, false) instead.
func TestTaskPGX02TryPointerPointerScanPlanNil(t *testing.T) {
	plan, nextTarget, ok := pgtype.TryPointerPointerScanPlan(nil)
	require.False(t, ok)
	require.Nil(t, plan)
	require.Nil(t, nextTarget)
}
