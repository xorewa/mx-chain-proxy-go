package holder

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryNodesListDisplay(t *testing.T) {
	t.Parallel()

	require.Empty(t, getNodesListAsString(nil))
	require.Equal(t, "first", getNodesListAsString([]*data.NodeData{
		{Address: "first"},
	}))
	require.Equal(t, "first, second, third", getNodesListAsString([]*data.NodeData{
		{Address: "first"},
		{Address: "second"},
		{Address: "third"},
	}))
}
