package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/multiversx/mx-chain-core-go/core"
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

func TestQualLocalnetGeneratedProxyGeometry(t *testing.T) {
	scripts, err := filepath.Abs(filepath.Join("..", "..", "..", "mx-chain-go", "scripts", "testnet", "include"))
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "package with spaces")
	source := filepath.Join(directory, "proxy source")
	for _, path := range []string{filepath.Join(source, "config/apiConfig"), filepath.Join(directory, "node/config"), filepath.Join(directory, "proxy/config")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for path, raw := range map[string]string{
		filepath.Join(source, "config/config.toml"):            "[GeneralSettings]\nServerPort = 8080\n[[Observers]]\nShardId = 0\nAddress = \"http://192.0.2.1:8080\"\n",
		filepath.Join(source, "config/apiConfig/v1_0.toml"):    "experimental route fixture",
		filepath.Join(directory, "node/config/economics.toml"): "experimental economics fixture",
		filepath.Join(directory, "node/config/external.toml"):  "experimental external fixture",
		filepath.Join(directory, "node/config/walletKey.pem"):  "synthetic fixture, no key material",
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("/bin/bash", "--noprofile", "--norc", "-c", `source "$CONFIG_FUNCTIONS"; copyProxyConfig && updateProxyConfig`)
	command.Env = []string{"PATH=/usr/bin:/bin", "CONFIG_FUNCTIONS=" + filepath.Join(scripts, "config.sh"), "TESTNETDIR=" + directory, "PROXYDIR=" + source,
		"PORT_PROXY=7950", "SHARDCOUNT=3", "SHARD_OBSERVERCOUNT=1", "META_OBSERVERCOUNT=1", "PORT_ORIGIN_OBSERVER_REST=10000", fmt.Sprintf("METASHARD_ID=%d", core.MetachainShardId)}
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("proxy configuration generation: %v: %s", err, output)
	}
	cfg, err := loadMainConfig(filepath.Join(directory, "proxy/config/config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GeneralSettings.ServerPort != 7950 || len(cfg.Observers) != 4 {
		t.Fatalf("native proxy loader lost localnet geometry: port=%d observers=%d", cfg.GeneralSettings.ServerPort, len(cfg.Observers))
	}
	for index, shard := range []uint32{0, 1, 2, core.MetachainShardId} {
		if cfg.Observers[index].ShardId != shard || cfg.Observers[index].Address != fmt.Sprintf("http://127.0.0.1:%d", 10000+index) {
			t.Fatalf("wrong native observer mapping: %+v", cfg.Observers[index])
		}
	}
}
