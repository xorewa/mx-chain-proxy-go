package metrics

import (
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/stretchr/testify/require"
)

func TestStatusMetrics_GetAllSnapshotIsolation(t *testing.T) {
	sm := NewStatusMetrics()
	sm.AddRequestData("/network/config", false, 4*time.Millisecond)
	snapshot := sm.GetAll()
	want := data.EndpointMetrics{NumRequests: 1, TotalResponseTime: 4 * time.Millisecond,
		LowestResponseTime: 4 * time.Millisecond, HighestResponseTime: 4 * time.Millisecond}
	sm.AddRequestData("/network/config", true, 20*time.Millisecond)
	require.Equal(t, want, *snapshot["/network/config"], "subsequent requests must not mutate a returned snapshot")
	*snapshot["/network/config"] = data.EndpointMetrics{}
	delete(snapshot, "/network/config")
	require.Equal(t, &data.EndpointMetrics{NumRequests: 2, NumErrors: 1, TotalResponseTime: 24 * time.Millisecond,
		LowestResponseTime: 4 * time.Millisecond, HighestResponseTime: 20 * time.Millisecond}, sm.GetAll()["/network/config"],
		"caller mutations must not change server metrics")
}

func TestStatusMetrics_SnapshotConcurrentEncoding(t *testing.T) {
	sm := NewStatusMetrics()
	sm.AddRequestData("/network/config", false, time.Millisecond)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			sm.AddRequestData("/network/config", true, time.Millisecond)
		}
	}()
	for i := 0; i < 500; i++ {
		_, err := json.Marshal(sm.GetAll())
		require.NoError(t, err)
		_ = sm.GetMetricsForPrometheus()
	}
	wg.Wait()
	require.Equal(t, uint64(501), sm.GetAll()["/network/config"].NumRequests)
}

func TestStatusMetrics_OutputCompatibility(t *testing.T) {
	sm := NewStatusMetrics()
	b, err := json.Marshal(sm.GetAll())
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(b))
	require.Empty(t, sm.GetMetricsForPrometheus())
	for _, endpoint := range []string{"/network/config", "/network/esdts"} {
		sm.AddRequestData(endpoint, false, 4*time.Millisecond)
		sm.AddRequestData(endpoint, true, 20*time.Millisecond)
		sm.AddRequestData(endpoint, false, 2*time.Millisecond)
	}
	b, err = json.Marshal(sm.GetAll())
	require.NoError(t, err)
	require.JSONEq(t, `{"/network/config":{"num_requests":3,"num_errors":1,"total_response_time":26000000,"lowest_response_time":2000000,"highest_response_time":20000000},"/network/esdts":{"num_requests":3,"num_errors":1,"total_response_time":26000000,"lowest_response_time":2000000,"highest_response_time":20000000}}`, string(b))
	lines := strings.Split(strings.TrimSpace(sm.GetMetricsForPrometheus()), "\n")
	sort.Strings(lines)
	want := []string{}
	for _, endpoint := range []string{"/network/config", "/network/esdts"} {
		want = append(want, `num_requests{endpoint="`+endpoint+`"} 3`, `num_errors{endpoint="`+endpoint+`"} 1`,
			`total_response_time_ns{endpoint="`+endpoint+`"} 26000000`, `highest_response_time_ns{endpoint="`+endpoint+`"} 20000000`,
			`lowest_response_time_ns{endpoint="`+endpoint+`"} 2000000`)
	}
	sort.Strings(want)
	require.Equal(t, want, lines)
	t.Logf("JSON=%s", b)
	t.Logf("PROMETHEUS=%q", lines)
}
