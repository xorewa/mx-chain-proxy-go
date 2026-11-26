package shared

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/stretchr/testify/require"
)

func TestOrdinarySuccessfulResponseDisplay(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	require.Nil(t, ctx.Request)

	RespondWith(ctx, http.StatusOK, map[string]string{"display-label": "sample"}, "", data.ReturnCodeSuccess)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))
	require.JSONEq(t, `{"data":{"display-label":"sample"},"error":"","code":"successful"}`, recorder.Body.String())
}
