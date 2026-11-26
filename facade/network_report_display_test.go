package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryNetworkReportForwarding(t *testing.T) {
	t.Parallel()

	status := &data.GenericAPIResponse{
		Data: map[string]uint64{"display-height": 42},
		Code: data.ReturnCodeSuccess,
	}
	economics := &data.GenericAPIResponse{
		Data: map[string]string{"display-total": "100"},
		Code: data.ReturnCodeSuccess,
	}
	var statusCalls, economicsCalls int
	pf := &ProxyFacade{
		nodeStatusProc: &mock.NodeStatusProcessorStub{
			GetNetworkMetricsCalled: func(shardID uint32) (*data.GenericAPIResponse, error) {
				statusCalls++
				require.Equal(t, uint32(1), shardID)
				return status, nil
			},
			GetEconomicsDataMetricsCalled: func() (*data.GenericAPIResponse, error) {
				economicsCalls++
				return economics, nil
			},
		},
	}

	gotStatus, err := pf.GetNetworkStatusMetrics(1)
	require.NoError(t, err)
	require.Equal(t, status, gotStatus)
	gotEconomics, err := pf.GetEconomicsDataMetrics()
	require.NoError(t, err)
	require.Equal(t, economics, gotEconomics)
	require.Equal(t, 1, statusCalls)
	require.Equal(t, 1, economicsCalls)
}
