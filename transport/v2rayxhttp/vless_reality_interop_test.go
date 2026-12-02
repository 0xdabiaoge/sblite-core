//go:build with_utls

package v2rayxhttp_test

import (
	"testing"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
)

// TestVLESSXHTTPRealityInterop is the primary target combination for
// Biao-Box: VLESS + XHTTP + Reality, in both directions against Xray.
// Server mode is auto; clients use stream-one (and auto for coverage).
func TestVLESSXHTTPRealityInterop(t *testing.T) {
	xrayBinary := requireXRayBinary(t)
	privateKey, publicKey := interopRealityKeyPair(t)
	const serverName = "xhttp.test"
	const shortID = "0123456789abcdef"

	for _, clientMode := range []string{"stream-one", "auto"} {
		t.Run(clientMode+"/biaobox-client-to-xray-server", func(t *testing.T) {
			testVLESSClientToXRayRealityServer(t, xrayBinary, privateKey, publicKey, serverName, shortID, "auto", clientMode)
		})
		t.Run(clientMode+"/xray-client-to-biaobox-server", func(t *testing.T) {
			testXRayClientToVLESSRealityServer(t, xrayBinary, privateKey, publicKey, serverName, shortID, "auto", clientMode)
		})
	}
}

func testVLESSClientToXRayRealityServer(t *testing.T, xrayBinary, privateKey, publicKey, serverName, shortID, serverMode, clientMode string) {
	serverPort, proxyPort := interopPort(t), interopPort(t)
	targetPort, closeTarget := interopEchoServer(t)
	defer closeTarget()
	userID := interopUUID(t)
	fallbackPort, closeFallback := interopRealityFallback(t, serverName)
	defer closeFallback()

	startXRay(t, xrayBinary, serverPort, xrayVLESSRealityServerConfig(serverPort, fallbackPort, userID, privateKey, serverName, shortID, serverMode))
	startInteropBox(t, option.Options{
		Inbounds: []option.Inbound{{Type: C.TypeSOCKS, Options: &option.SocksInboundOptions{ListenOptions: interopListen(proxyPort)}}},
		Outbounds: []option.Outbound{{
			Type: C.TypeVLESS,
			Options: &option.VLESSOutboundOptions{
				ServerOptions:               option.ServerOptions{Server: "127.0.0.1", ServerPort: serverPort},
				UUID:                        userID,
				OutboundTLSOptionsContainer: option.OutboundTLSOptionsContainer{TLS: interopRealityClientTLS(serverName, publicKey, shortID)},
				Transport:                   interopTransport(clientMode),
			},
		}},
	})
	interopPingPong(t, proxyPort, targetPort)
}

func testXRayClientToVLESSRealityServer(t *testing.T, xrayBinary, privateKey, publicKey, serverName, shortID, serverMode, clientMode string) {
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
				Transport: interopTransport(serverMode),
			},
		}},
		Outbounds: []option.Outbound{{Type: C.TypeDirect}},
	})
	startXRay(t, xrayBinary, proxyPort, xrayVLESSRealityClientConfig(proxyPort, serverPort, userID, publicKey, serverName, shortID, clientMode))
	interopPingPong(t, proxyPort, targetPort)
}

func xrayVLESSRealityServerConfig(port, fallbackPort uint16, userID, privateKey, serverName, shortID, mode string) map[string]any {
	return map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{map[string]any{
			"listen": "127.0.0.1", "port": port, "protocol": "vless",
			"settings": map[string]any{
				"clients":    []any{map[string]any{"id": userID, "flow": ""}},
				"decryption": "none",
			},
			"streamSettings": xrayXHTTPRealityStreamSettings("server", fallbackPort, privateKey, "", serverName, shortID, mode),
		}},
		"outbounds": []any{map[string]any{
			"protocol": "freedom",
			"settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow"}}},
		}},
	}
}

func xrayVLESSRealityClientConfig(proxyPort, serverPort uint16, userID, publicKey, serverName, shortID, mode string) map[string]any {
	return map[string]any{
		"log":      map[string]any{"loglevel": "warning"},
		"inbounds": []any{map[string]any{"listen": "127.0.0.1", "port": proxyPort, "protocol": "socks", "settings": map[string]any{"udp": false}}},
		"outbounds": []any{map[string]any{
			"protocol": "vless",
			"settings": map[string]any{"vnext": []any{map[string]any{
				"address": "127.0.0.1",
				"port":    serverPort,
				"users":   []any{map[string]any{"id": userID, "encryption": "none", "flow": ""}},
			}}},
			"streamSettings": xrayXHTTPRealityStreamSettings("client", 0, "", publicKey, serverName, shortID, mode),
		}},
	}
}
