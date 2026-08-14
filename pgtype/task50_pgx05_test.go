package pgtype_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// TestTaskPGX05TextArrayDecodeDimensionElementMismatch is a regression test for
// a bug in pgtype.ArrayCodec.decodeText where the parsed array dimensions and
// the number of parsed elements could disagree.
//
// A text-format array with inconsistent brace nesting, such as `{{{}0}}` or
// `{{},{1}}`, parses to implicit dimensions whose cardinality is smaller than
// the number of collected elements. decodeText calls SetDimensions with those
// dimensions, which allocates a destination of the (smaller) cardinality, and
// then loops over every parsed element calling ScanIndex(i) on that
// destination. When more elements were collected than the dimensions describe,
// ScanIndex indexes past the end of the value SetDimensions sized and panics
// with "reflect: slice index out of range".
//
// The malformed input must instead be reported as an error and must never
// panic.
func TestTaskPGX05TextArrayDecodeDimensionElementMismatch(t *testing.T) {
	m := pgtype.NewMap()

	for _, src := range []string{`{{{}0}}`, `{{},{1}}`} {
		var v any
		plan := m.PlanScan(pgtype.Int4ArrayOID, pgtype.TextFormatCode, &v)
		require.NotNil(t, plan, "expected a scan plan for %q", src)

		// A malformed text array whose dimensions and element count disagree
		// must be surfaced as an error, not crash with a slice out of range.
		require.Errorf(t, plan.Scan([]byte(src), &v), "src %q", src)
	}
}
