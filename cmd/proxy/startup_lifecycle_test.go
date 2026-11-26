package main

import (
	"testing"

	"github.com/multiversx/mx-chain-proxy-go/config"
	"github.com/multiversx/mx-chain-proxy-go/metrics"
	"github.com/stretchr/testify/require"
)

func TestStartWebServerReturnsConfigurationErrorWithoutListener(t *testing.T) {
	// Invalid local configuration returns before a server object or listener
	// can be created. This checks the wrapper's ordinary error propagation.
	server, err := startWebServer(
		&qualLocalnetVersions{},
		&config.Config{},
		config.CredentialsConfig{},
		metrics.NewStatusMetrics(),
		false,
		false,
		"",
	)
	require.ErrorContains(t, err, "RateLimitWindowDurationSeconds")
	require.Nil(t, server)
}
