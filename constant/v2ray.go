package constant

const (
	V2RayTransportTypeHTTP        = "http"
	V2RayTransportTypeWebsocket   = "ws"
	V2RayTransportTypeQUIC        = "quic"
	V2RayTransportTypeGRPC        = "grpc"
	V2RayTransportTypeHTTPUpgrade = "httpupgrade"
	V2RayTransportTypeXHTTP       = "xhttp"
	// V2RayTransportTypeSplitHTTP is the legacy Xray name for XHTTP.
	// Incoming configs may use this alias; outgoing configs are written as "xhttp".
	V2RayTransportTypeSplitHTTP = "splithttp"
)
