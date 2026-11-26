package data

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOrdinaryDurationJSONDisplay(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		value time.Duration
		want  string
	}{
		{name: "zero", value: 0, want: `"0s"`},
		{name: "milliseconds", value: 1250 * time.Millisecond, want: `"1.25s"`},
		{name: "hours and minutes", value: 2*time.Hour + 5*time.Minute, want: `"2h5m0s"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := json.Marshal(Duration{Duration: tc.value})
			require.NoError(t, err)
			require.Equal(t, tc.want, string(encoded))
		})
	}
}
