package facade_test

import (
	"errors"
	"testing"

	"github.com/multiversx/mx-chain-core-go/core"
	"github.com/multiversx/mx-chain-proxy-go/facade"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestProxyFacadeForwardsPoolCountReport(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("pool report unavailable")
	filter := core.OptionalUint32{Value: 1, HasValue: true}
	counts := map[uint32]uint64{1: 7}
	processor := &mock.NodeStatusProcessorStub{
		GetTransactionsPoolCountsCalled: func(arg core.OptionalUint32) (map[uint32]uint64, error) {
			if arg == filter {
				return counts, nil
			}
			require.Equal(t, core.OptionalUint32{}, arg)
			return nil, wantErr
		},
	}
	pf, err := facade.NewProxyFacade(
		&mock.ActionsProcessorStub{},
		&mock.AccountProcessorStub{},
		&mock.TransactionProcessorStub{},
		&mock.SCQueryServiceStub{},
		&mock.NodeGroupProcessorStub{},
		&mock.ValidatorStatisticsProcessorStub{},
		&mock.FaucetProcessorStub{},
		processor,
		&mock.BlockProcessorStub{},
		&mock.BlocksProcessorStub{},
		&mock.ProofProcessorStub{},
		publicKeyConverter,
		&mock.ESDTSuppliesProcessorStub{},
		&mock.StatusProcessorStub{},
		&mock.AboutInfoProcessorStub{},
	)
	require.NoError(t, err)

	actual, err := pf.GetTransactionsPoolCounts(filter)
	require.NoError(t, err)
	require.Equal(t, counts, actual)
	actual, err = pf.GetTransactionsPoolCounts(core.OptionalUint32{})
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, actual)
}
