package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryTokenReportForwarding(t *testing.T) {
	t.Parallel()

	const token = "SAMPLE-abcdef"
	supply := &data.ESDTSupplyResponse{
		Data: data.ESDTSupply{
			Supply: "100", InitialMinted: "100", Minted: "10", Burned: "10",
		},
		Code: data.ReturnCodeSuccess,
	}
	issued := &data.GenericAPIResponse{
		Data: []string{token},
		Code: data.ReturnCodeSuccess,
	}
	var supplyCalls, listCalls int
	pf := &ProxyFacade{
		esdtSuppliesProc: &mock.ESDTSuppliesProcessorStub{
			GetESDTSupplyCalled: func(identifier string) (*data.ESDTSupplyResponse, error) {
				supplyCalls++
				require.Equal(t, token, identifier)
				return supply, nil
			},
		},
		nodeStatusProc: &mock.NodeStatusProcessorStub{
			GetAllIssuedESDTsCalled: func(tokenType string) (*data.GenericAPIResponse, error) {
				listCalls++
				require.Equal(t, data.FungibleTokens, tokenType)
				return issued, nil
			},
		},
	}

	gotSupply, err := pf.GetESDTSupply(token)
	require.NoError(t, err)
	require.Equal(t, supply, gotSupply)
	gotIssued, err := pf.GetAllIssuedESDTs(data.FungibleTokens)
	require.NoError(t, err)
	require.Equal(t, issued, gotIssued)
	require.Equal(t, 1, supplyCalls)
	require.Equal(t, 1, listCalls)
}
