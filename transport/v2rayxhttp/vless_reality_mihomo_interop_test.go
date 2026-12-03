//go:build with_utls

package v2rayxhttp_test

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"

	"github.com/stretchr/testify/require"
)

// TestVLESSXHTTPRealityMihomoInterop checks the product default: a Mihomo
// client with support-x25519mlkem768: true can complete VLESS + XHTTP +
// Reality against a Biao-Box server. Set XHTTP_MIHOMO_BINARY to run it.
func TestVLESSXHTTPRealityMihomoInterop(t *testing.T) {
	mihomoBinary := requireMihomoBinary(t)
	privateKey, publicKey := interopRealityKeyPair(t)
	const serverName = "xhttp.test"
	const shortID = "0123456789abcdef"
	const path = "/xhttp/"

	serverPort, proxyPort := interopPort(t), interopPort(t)
	targetPort, closeTarget := interopEchoServer(t)
	defer closeTarget()
	userID := interopUUID(t)
	fallbackPort, closeFallback := interopRealityFallback(t, serverName)
	defer closeFallback()

	startInteropBox(t, option.Options{
		Inbounds: []option.Inbound{{
			Type: C.TypeVLESS,
			Options: &option.VLESSInboundOptions{
				ListenOptions: interopListen(serverPort),
				Users:         []option.VLESSUser{{UUID: userID}},
				InboundTLSOptionsContainer: option.InboundTLSOptionsContainer{
					TLS: interopRealityServerTLS(fallbackPort, privateKey, serverName, shortID),
				},
				Transport: interopTransport("auto"),
			},
		}},
		Outbounds: []option.Outbound{{Type: C.TypeDirect}},
	})

	startMihomo(t, mihomoBinary, proxyPort, fmt.Sprintf(`
mixed-port: %d
allow-lan: false
mode: rule
log-level: warning
proxies:
  - name: xhttp-reality
    type: vless
    server: 127.0.0.1
    port: %d
    uuid: %s
    tls: true
    network: xhttp
    servername: %s
    alpn: [h2]
    client-fingerprint: chrome
    reality-opts:
      public-key: %s
      short-id: %s
      support-x25519mlkem768: true
    xhttp-opts:
      path: %s
      mode: stream-one
proxy-groups:
  - name: PROXY
    type: select
    proxies: [xhttp-reality]
rules:
  - MATCH,PROXY
`, proxyPort, serverPort, userID, serverName, publicKey, shortID, path))

	interopPingPong(t, proxyPort, targetPort)
}

func requireMihomoBinary(t testing.TB) string {
	t.Helper()
	binary := os.Getenv("XHTTP_MIHOMO_BINARY")
	if binary == "" {
		t.Skip("set XHTTP_MIHOMO_BINARY to run Mihomo REALITY interoperability tests")
	}
	_, err := os.Stat(binary)
	require.NoError(t, err)
	return binary
}

func startMihomo(t testing.TB, binary string, port uint16, config string) {
	t.Helper()
	configPath := filepath.Join(t.TempDir(), "mihomo.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte(config), 0o600))
	ctx, cancel := context.WithCancel(context.Background())
	command := exec.CommandContext(ctx, binary, "-d", t.TempDir(), "-f", configPath)
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	require.NoError(t, command.Start())
	t.Cleanup(func() {
		cancel()
		_ = command.Wait()
		if t.Failed() {
			t.Logf("Mihomo output:\n%s", output.String())
		}
	})
	for range 50 {
		if command.ProcessState != nil {
			require.Failf(t, "Mihomo exited before becoming ready", "%s", output.String())
		}
		connection, dialErr := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))), 20*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	require.Failf(t, "Mihomo did not become ready", "%s", output.String())
}
