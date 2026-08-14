package pgtype_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// TestTaskPGX04CompositeTextUnterminatedQuotedField: A quote or escape may consume
// the final right parenthesis of a composite text value (e.g. the inputs
// ("), ("\) or (""") shown with ASCII quotes), leaving an unterminated quoted
// field. The scanner must report a parse error instead of reading past the end
// of the source and panicking.
func TestTaskPGX04CompositeTextUnterminatedQuotedField(t *testing.T) {
	for _, src := range []string{
		"(\u0022)",
		"(\u0022\u005c)",
		"(\u0022\u0022\u0022)",
	} {
		scanner := pgtype.NewCompositeTextScanner(pgtype.NewMap(), []byte(src))
		for scanner.Next() {
		}
		require.Errorf(t, scanner.Err(), "src %q", src)
	}
}

// TestTaskPGX04CompositeTextEmptyQuotedField: a well-formed empty quoted field
// must still parse cleanly.
func TestTaskPGX04CompositeTextEmptyQuotedField(t *testing.T) {
	scanner := pgtype.NewCompositeTextScanner(pgtype.NewMap(), []byte("(\u0022\u0022)"))
	require.True(t, scanner.Next())
	require.Equal(t, []byte{}, scanner.Bytes())
	require.False(t, scanner.Next())
	require.NoError(t, scanner.Err())
}
