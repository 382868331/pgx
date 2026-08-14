package pgtype_test

import (
	"encoding/binary"
	"testing"

	"github.com/jackc/pgx/v5/internal/pgio"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// TestTaskPGX03LargeNDigits: the binary numeric digit loop ran (ndigits+3)/4
// times, but ndigits is the uint16 it was read into and the +3 happened before
// the conversion to int. With ndigits=65533 the addition wraps to 0, the loop
// does not run at all, and every digit is silently dropped, so a malicious
// value is silently decoded to zero instead of being rejected or decoded
// correctly. After the fix the value must decode to exactly 1.
func TestTaskPGX03LargeNDigits(t *testing.T) {
	const ndigits = 65533 // ndigits+3 overflows uint16

	buf := make([]byte, 0, 8+ndigits*2)
	buf = pgio.AppendUint16(buf, ndigits)
	buf = pgio.AppendInt16(buf, 0)  // weight
	buf = pgio.AppendUint16(buf, 0) // sign: positive
	buf = pgio.AppendInt16(buf, 0)  // dscale

	// All digits zero except the least significant, so the accumulated value is
	// exactly 1 and the big.Int multiplications stay cheap.
	buf = append(buf, make([]byte, ndigits*2)...)
	binary.BigEndian.PutUint16(buf[len(buf)-2:], 1)

	m := pgtype.NewMap()
	var n pgtype.Numeric
	plan := m.PlanScan(pgtype.NumericOID, pgtype.BinaryFormatCode, &n)
	require.NotNil(t, plan)
	require.NoError(t, plan.Scan(buf, &n))

	require.True(t, n.Valid)
	require.NotNil(t, n.Int)
	// Before the fix the digits were skipped entirely and this was 0.
	require.Equal(t, int64(1), n.Int.Int64())
	require.Equal(t, int32((0-ndigits+1)*4), n.Exp)
}

// TestTaskPGX03TrailingBytes: the last digit group is read based on the bytes
// remaining in the source (min(len(src)/2, 4)) instead of how many digits are
// left to read. A numeric that declares 1 digit but carries extra bytes after
// the digits has those extra bytes read in as part of the number, silently
// shifting the result instead of returning a format error. After the fix the
// trailing bytes must be reported as an error.
func TestTaskPGX03TrailingBytes(t *testing.T) {
	buf := make([]byte, 0, 12)
	buf = pgio.AppendUint16(buf, 1) // ndigits
	buf = pgio.AppendInt16(buf, 0)  // weight
	buf = pgio.AppendUint16(buf, 0) // sign: positive
	buf = pgio.AppendInt16(buf, 0)  // dscale
	buf = pgio.AppendUint16(buf, 1) // the single digit
	buf = pgio.AppendUint16(buf, 0) // trailing bytes after the digits

	m := pgtype.NewMap()
	var n pgtype.Numeric
	plan := m.PlanScan(pgtype.NumericOID, pgtype.BinaryFormatCode, &n)
	require.NotNil(t, plan)
	require.Error(t, plan.Scan(buf, &n))
}
