package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryEpochReportForwarding(t *testing.T) {
	t.Parallel()

	first := &data.GenericAPIResponse{
		Data: map[string]string{"display-label": "first"},
		Code: data.ReturnCodeSuccess,
	}
	second := &data.GenericAPIResponse{
		Data: map[string]string{"display-label": "second"},
		Code: data.ReturnCodeSuccess,
	}
	var firstCalls, secondCalls int
	pf := &ProxyFacade{
		nodeStatusProc: &mock.NodeStatusProcessorStub{
			GetEnableEpochsMetricsCalled: func() (*data.GenericAPIResponse, error) {
				firstCalls++
				return first, nil
			},
			GetEnableEpochsMetricsV2Called: func() (*data.GenericAPIResponse, error) {
				secondCalls++
				return second, nil
			},
		},
	}

	gotFirst, err := pf.GetEnableEpochsMetrics()
	require.NoError(t, err)
	require.Same(t, first, gotFirst)
	require.Equal(t, 1, firstCalls)
	require.Zero(t, secondCalls)

	gotSecond, err := pf.GetEnableEpochsMetricsV2()
	require.NoError(t, err)
	require.Same(t, second, gotSecond)
	require.Equal(t, 1, firstCalls)
	require.Equal(t, 1, secondCalls)
}
