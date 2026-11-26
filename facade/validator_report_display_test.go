package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryValidatorReportUnwrapping(t *testing.T) {
	t.Parallel()

	statistics := map[string]*data.ValidatorApiResponse{
		"display-entry": {NumValidatorSuccess: 5},
	}
	calls := 0
	pf := &ProxyFacade{
		valStatsProc: &mock.ValidatorStatisticsProcessorStub{
			GetValidatorStatisticsCalled: func() (*data.ValidatorStatisticsResponse, error) {
				calls++
				return &data.ValidatorStatisticsResponse{Statistics: statistics}, nil
			},
		},
	}

	got, err := pf.ValidatorStatistics()
	require.NoError(t, err)
	require.Equal(t, statistics, got)
	require.Equal(t, 1, calls)
}
