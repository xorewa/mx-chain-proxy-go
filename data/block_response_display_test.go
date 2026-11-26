package data

import (
	"testing"

	"github.com/multiversx/mx-chain-core-go/data/api"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryBlockResponseDisplayMetadata(t *testing.T) {
	t.Parallel()

	block := &BlockApiResponse{
		Data: BlockApiResponsePayload{
			Block: api.Block{Hash: "display-block", Nonce: 42},
		},
		Code: ReturnCodeSuccess,
	}
	require.Equal(t, "display-block", block.Hash())
	require.Equal(t, uint64(42), block.Nonce())

	hyperblock := NewHyperblockApiResponse(api.Hyperblock{
		Hash:  "display-hyperblock",
		Nonce: 18,
	})
	require.Equal(t, ReturnCodeSuccess, hyperblock.Code)
	require.Empty(t, hyperblock.Error)
	require.Equal(t, "display-hyperblock", hyperblock.Hash())
	require.Equal(t, uint64(18), hyperblock.Nonce())
}
