package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/multiversx/mx-chain-proxy-go/config"
	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/multiversx/mx-chain-proxy-go/metrics"
)

func TestQualLocalnetProxyAcceptsRestAPIInterface(t *testing.T) {
	if os.Getenv("QUAL_PROXY_INTERFACE_HELP") == "1" {
		os.Args = []string{"proxy", "--rest-api-interface", "127.0.0.1:7950", "--help"}
		main()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestQualLocalnetProxyAcceptsRestAPIInterface$")
	command.Env = append(os.Environ(), "QUAL_PROXY_INTERFACE_HELP=1")
	output, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "rest-api-interface") {
		t.Fatalf("proxy does not admit an explicit REST interface: %v: %s", err, output)
	}
}

type qualLocalnetVersions struct{ err error }

func (*qualLocalnetVersions) AddVersion(string, *data.VersionData) error { return nil }
func (v *qualLocalnetVersions) GetAllVersions() (map[string]*data.VersionData, error) {
	return map[string]*data.VersionData{}, v.err
}
func (*qualLocalnetVersions) IsInterfaceNil() bool { return false }

func TestQualLocalnetProxyServerInterface(t *testing.T) {
	for _, tc := range []struct{ address, want string }{
		{"", ":7950"},
		{"127.0.0.1:7950", "127.0.0.1:7950"},
		{"[::1]:7950", "[::1]:7950"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			cfg := &config.Config{GeneralSettings: config.GeneralSettingsConfig{ServerPort: 7950, RateLimitWindowDurationSeconds: 1}}
			server, err := createWebServer(&qualLocalnetVersions{}, cfg, config.CredentialsConfig{}, metrics.NewStatusMetrics(), false, false, tc.address)
			if err != nil {
				t.Fatal(err)
			}
			if server.Addr != tc.want {
				t.Fatalf("REST interface lost before native HTTP listener: got %q want %q", server.Addr, tc.want)
			}
		})
	}
}

func TestQualLocalnetProxyServerRefusals(t *testing.T) {
	cfg := &config.Config{}
	server, err := createWebServer(&qualLocalnetVersions{}, cfg, config.CredentialsConfig{}, metrics.NewStatusMetrics(), false, false, "127.0.0.1:7950")
	if err == nil || server != nil {
		t.Fatal("invalid rate limit configuration accepted")
	}
	cfg.GeneralSettings.RateLimitWindowDurationSeconds = 1
	want := errors.New("registry unavailable")
	server, err = createWebServer(&qualLocalnetVersions{err: want}, cfg, config.CredentialsConfig{}, metrics.NewStatusMetrics(), false, false, "127.0.0.1:7950")
	if !errors.Is(err, want) || server != nil {
		t.Fatalf("registry refusal lost: %v", err)
	}
}

func TestQualLocalnetProxyLoopbackShutdown(t *testing.T) {
	if os.Getenv("QUAL_PROXY_LOOPBACK_SHUTDOWN") == "1" {
		cfg := &config.Config{GeneralSettings: config.GeneralSettingsConfig{ServerPort: 7950, RateLimitWindowDurationSeconds: 1}}
		server, err := startWebServer(&qualLocalnetVersions{}, cfg, config.CredentialsConfig{}, metrics.NewStatusMetrics(), false, false, "127.0.0.1:7950")
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client := &http.Client{Timeout: time.Second, Transport: &http.Transport{Proxy: nil}}
		defer client.CloseIdleConnections()
		deadline := time.Now().Add(3 * time.Second)
		for {
			response, err := client.Get("http://127.0.0.1:7950/")
			if err == nil {
				response.Body.Close()
				if response.StatusCode != http.StatusNotFound {
					t.Fatalf("unexpected native HTTP terminal: %d", response.StatusCode)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatal(err)
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := server.Close(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestQualLocalnetProxyLoopbackShutdown$")
	command.Env = append(os.Environ(), "QUAL_PROXY_LOOPBACK_SHUTDOWN=1")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("loopback HTTP health/shutdown: %v: %s", err, output)
	}
}

func TestQualLocalnetProxyListenFailureRemainsFatal(t *testing.T) {
	if os.Getenv("QUAL_PROXY_LISTEN_FAILURE") == "1" {
		cfg := &config.Config{GeneralSettings: config.GeneralSettingsConfig{RateLimitWindowDurationSeconds: 1}}
		_, err := startWebServer(&qualLocalnetVersions{}, cfg, config.CredentialsConfig{}, metrics.NewStatusMetrics(), false, false, "127.0.0.1:65536")
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestQualLocalnetProxyListenFailureRemainsFatal$")
	command.Env = append(os.Environ(), "QUAL_PROXY_LISTEN_FAILURE=1")
	output, err := command.CombinedOutput()
	exit, isExit := err.(*exec.ExitError)
	if !isExit || exit.ExitCode() != 1 || !strings.Contains(string(output), "cannot ListenAndServe()") {
		t.Fatalf("listener failure was hidden: %v: %s", err, output)
	}
}
