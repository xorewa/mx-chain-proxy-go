package process

import (
	"testing"
	"time"

	"github.com/multiversx/mx-chain-core-go/core"
	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/process/mock"
	"github.com/stretchr/testify/require"
)

func TestPoolCountReportsNodeStatusError(t *testing.T) {
	t.Parallel()

	const message = "node reporting error"
	nodeStatusProc, err := NewNodeStatusProcessor(&mock.ProcessorStub{
		GetObserversCalled: func(shardID uint32, _ data.ObserverDataAvailabilityType) ([]*data.NodeData, error) {
			require.Equal(t, uint32(1), shardID)
			return []*data.NodeData{{Address: "observer", ShardId: shardID}}, nil
		},
		CallGetRestEndPointCalled: func(_, path string, value interface{}) (int, error) {
			require.Equal(t, "/node/status", path)
			response, ok := value.(*data.GenericAPIResponse)
			require.True(t, ok)
			response.Error = message
			return 200, nil
		},
	}, &mock.GenericApiResponseCacherMock{}, time.Second)
	require.NoError(t, err)

	counts, err := nodeStatusProc.GetTransactionsPoolCounts(core.OptionalUint32{Value: 1, HasValue: true})
	require.EqualError(t, err, message)
	require.Nil(t, counts)
}
