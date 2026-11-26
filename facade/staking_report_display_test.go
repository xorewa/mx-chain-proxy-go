package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryStakingReportForwarding(t *testing.T) {
	t.Parallel()

	direct := &data.GenericAPIResponse{
		Data: map[string]string{"display-total": "42"},
		Code: data.ReturnCodeSuccess,
	}
	delegated := &data.GenericAPIResponse{
		Data: map[string]string{"display-total": "18"},
		Code: data.ReturnCodeSuccess,
	}
	var directCalls, delegatedCalls int
	pf := &ProxyFacade{
		nodeStatusProc: &mock.NodeStatusProcessorStub{
			GetDirectStakedInfoCalled: func() (*data.GenericAPIResponse, error) {
				directCalls++
				return direct, nil
			},
			GetDelegatedInfoCalled: func() (*data.GenericAPIResponse, error) {
				delegatedCalls++
				return delegated, nil
			},
		},
	}

	gotDirect, err := pf.GetDirectStakedInfo()
	require.NoError(t, err)
	require.Equal(t, direct, gotDirect)
	gotDelegated, err := pf.GetDelegatedInfo()
	require.NoError(t, err)
	require.Equal(t, delegated, gotDelegated)
	require.Equal(t, 1, directCalls)
	require.Equal(t, 1, delegatedCalls)
}
