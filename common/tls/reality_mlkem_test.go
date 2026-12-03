//go:build with_utls

package tls

import (
	"crypto/ecdh"
	"net"
	"testing"
	"time"

	utls "github.com/metacubex/utls"
	"github.com/stretchr/testify/require"
)

// TestChromeFingerprintOffersX25519MLKEM768 documents the product default:
// the chrome uTLS fingerprint must keep an X25519MLKEM768 key share in the
// ClientHello so current Xray REALITY servers will accept the handshake.
// REALITY auth itself remains X25519 ECDH (standalone share, else the X25519
// half of the hybrid share), matching Xray's client.
func TestChromeFingerprintOffersX25519MLKEM768(t *testing.T) {
	client := utls.UClient(&discardConn{}, &utls.Config{
		ServerName:         "xhttp.test",
		InsecureSkipVerify: true,
	}, utls.HelloChrome_Auto)
	require.NoError(t, client.BuildHandshakeState())

	var hasHybrid, hasX25519 bool
	for _, share := range client.HandshakeState.Hello.KeyShares {
		switch share.Group {
		case utls.X25519MLKEM768:
			hasHybrid = true
		case utls.X25519:
			hasX25519 = true
		}
	}
	require.True(t, hasHybrid, "chrome fingerprint must offer X25519MLKEM768")

	keys := client.HandshakeState.State13.KeyShareKeys
	require.NotNil(t, keys)
	ecdhe := keys.Ecdhe
	if ecdhe == nil {
		ecdhe = keys.MlkemEcdhe
	}
	require.NotNil(t, ecdhe, "fingerprint must provide an X25519 key for REALITY auth")
	require.Equal(t, ecdh.X25519(), ecdhe.Curve())
	if hasX25519 {
		require.NotNil(t, keys.Ecdhe, "standalone X25519 share should expose Ecdhe")
	}
}

type discardConn struct{}

func (discardConn) Read([]byte) (int, error)         { return 0, net.ErrClosed }
func (discardConn) Write(b []byte) (int, error)      { return len(b), nil }
func (discardConn) Close() error                     { return nil }
func (discardConn) LocalAddr() net.Addr              { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1} }
func (discardConn) RemoteAddr() net.Addr             { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2} }
func (discardConn) SetDeadline(time.Time) error      { return nil }
func (discardConn) SetReadDeadline(time.Time) error  { return nil }
func (discardConn) SetWriteDeadline(time.Time) error { return nil }
