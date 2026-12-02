package option

import (
	"testing"

	C "github.com/sagernet/sing-box/constant"

	"github.com/stretchr/testify/require"
)

func TestXHTTPTransportTypeAliasAndRoundTrip(t *testing.T) {
	var options V2RayTransportOptions
	err := options.UnmarshalJSON([]byte(`{"type":"splithttp","path":"/yourpath","mode":"auto","host":"www.example.com"}`))
	require.NoError(t, err)
	require.Equal(t, C.V2RayTransportTypeXHTTP, options.Type)
	require.Equal(t, "/yourpath", options.XHTTPOptions.Path)
	require.Equal(t, "auto", options.XHTTPOptions.Mode)
	require.Equal(t, "www.example.com", options.XHTTPOptions.Host)

	encoded, err := options.MarshalJSON()
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"type": "xhttp"`)
	require.NotContains(t, string(encoded), "splithttp")

	var again V2RayTransportOptions
	require.NoError(t, again.UnmarshalJSON(encoded))
	require.Equal(t, C.V2RayTransportTypeXHTTP, again.Type)
	require.Equal(t, options.XHTTPOptions.Path, again.XHTTPOptions.Path)
	require.Equal(t, options.XHTTPOptions.Mode, again.XHTTPOptions.Mode)
}
