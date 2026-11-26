package facade

import (
	"testing"
	"time"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryStatusReportForwarding(t *testing.T) {
	t.Parallel()

	wantMetrics := map[string]*data.EndpointMetrics{
		"/display": {NumRequests: 3, NumErrors: 1, TotalResponseTime: 12 * time.Millisecond},
	}
	const wantText = "num_requests{endpoint=\"/display\"} 3\n"
	var mapCalls, textCalls int
	pf := &ProxyFacade{
		statusProc: &mock.StatusProcessorStub{
			GetMetricsCalled: func() map[string]*data.EndpointMetrics {
				mapCalls++
				return wantMetrics
			},
			GetMetricsForPrometheusCalled: func() string {
				textCalls++
				return wantText
			},
		},
	}
	require.Equal(t, wantMetrics, pf.GetMetrics())
	require.Equal(t, wantText, pf.GetMetricsForPrometheus())
	require.Equal(t, 1, mapCalls)
	require.Equal(t, 1, textCalls)
}
