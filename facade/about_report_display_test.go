package facade

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/facade/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryAboutReportForwarding(t *testing.T) {
	t.Parallel()

	about := &data.GenericAPIResponse{
		Data: data.AboutInfo{AppVersion: "display-version", CommitID: "display-revision"},
		Code: data.ReturnCodeSuccess,
	}
	versions := &data.GenericAPIResponse{
		Data: data.NodesVersionProxyResponseData{
			Versions: map[uint32][]string{0: {"display-version"}},
		},
		Code: data.ReturnCodeSuccess,
	}
	var aboutCalls, versionCalls int
	pf := &ProxyFacade{
		aboutInfoProc: &mock.AboutInfoProcessorStub{
			GetAboutInfoCalled: func() *data.GenericAPIResponse {
				aboutCalls++
				return about
			},
			GetNodesVersionsCalled: func() (*data.GenericAPIResponse, error) {
				versionCalls++
				return versions, nil
			},
		},
	}
	gotAbout, err := pf.GetAboutInfo()
	require.NoError(t, err)
	require.Equal(t, about, gotAbout)
	gotVersions, err := pf.GetNodesVersions()
	require.NoError(t, err)
	require.Equal(t, versions, gotVersions)
	require.Equal(t, 1, aboutCalls)
	require.Equal(t, 1, versionCalls)
}
