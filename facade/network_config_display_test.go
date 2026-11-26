package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryNetworkConfigReportForwarding(t *testing.T) {
	t.Parallel()

	report := &data.GenericAPIResponse{
		Data: map[string]string{"display-label": "example"},
		Code: data.ReturnCodeSuccess,
	}
	calls := 0
	pf := &ProxyFacade{
		nodeStatusProc: &mock.NodeStatusProcessorStub{
			GetConfigMetricsCalled: func() (*data.GenericAPIResponse, error) {
				calls++
				return report, nil
			},
		},
	}

	got, err := pf.GetNetworkConfigMetrics()
	require.NoError(t, err)
	require.Same(t, report, got)
	require.Equal(t, 1, calls)
}
