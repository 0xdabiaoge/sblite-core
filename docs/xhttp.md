# XHTTP transport (Biao-Box)

This page documents the **XHTTP** V2Ray transport added in **Biao-Box**, an independently maintained derivative of [sing-box](https://github.com/SagerNet/sing-box) v1.14.7. Official sing-box does not include this transport. Biao-Box is not an official SagerNet release.

The wire protocol follows Xray-core's XHTTP (formerly SplitHTTP). The legacy type name `splithttp` is accepted when reading config, but configs are written as `xhttp`.

HTTP/3 is optional and requires a `with_quic` build, standard TLS, and ALPN `h3`. HTTP/3 cannot be combined with Reality or uTLS. For VLESS + XHTTP + Reality, use HTTP/2 (Reality inner ALPN `h2`), leave `users[].flow` empty, and do not enable mux or Vision.

Recommended first deployment: server `mode: auto`, client `mode: stream-one`.

## Options

```json
{
  "type": "xhttp",
  "host": "",
  "path": "",
  "mode": "auto",
  "x_padding_bytes": { "from": 100, "to": 1000 },
  "sc_max_each_post_bytes": { "from": 1000000, "to": 1000000 }
}
```

XHTTP is compatible with Xray's XHTTP transport. It carries one logical
bidirectional connection as a streaming download plus either a streaming or
packetized upload. HTTP/1.1, HTTP/2 and h2c are supported.

Unless noted otherwise, client and server must use the same values. A range is
an inclusive `{ "from": n, "to": n }` random range. A zero range selects that
field's protocol default; non-zero ranges must have `from > 0` and `to >= from`.

### type

Must be `xhttp`.

### Range objects

Every XHTTP range object has these fields:

* `from`: inclusive lower bound.
* `to`: inclusive upper bound. When it is `0`, the whole range uses the
  documented protocol default.

### host

The expected HTTP `Host`. The client uses it as the request host; a non-empty
value makes the server reject other hosts. Do not put `Host` in `headers`.

### path

Base request path. An empty value becomes `/`; a leading `/` is added when
missing. The value may include a query string, which is kept on every request.
The server accepts this base path followed by the session and sequence path
components when those placements use `path`.

### mode

The upload mode:

* `stream-one`: one full-duplex request carries both directions.
* `stream-up`: a GET download request plus a streaming upload request.
* `packet-up`: a GET download request plus ordered, independent upload
  requests.
* `auto` (default): `packet-up`; with REALITY it selects `stream-one`, or
  `stream-up` when `download_settings` is configured.

`download_settings` cannot be used with `stream-one`. An
`uplink_http_method` of `GET` is only valid with `packet-up` (or `auto`, which
resolves to it outside REALITY).

### headers

Additional request headers. `Host` is forbidden. The same values should be
configured on both ends when the fronting server validates them.

### x_padding_bytes

Inclusive byte range for request and response padding. Default: `100` to
`1000`. Padding is required by this implementation; a zero range means the
default rather than disabled.

### x_padding_obfs_mode

Enables the configurable padding shape below. Default: `false`. When false,
the wire format is fixed to `Referer: ...?x_padding=XXXXX` for requests and an
`X-Padding` response header; `x_padding_key`, `x_padding_header`,
`x_padding_placement`, and `x_padding_method` are ignored.

### x_padding_key

Query or cookie key for padding when `x_padding_obfs_mode` is enabled. Default:
`x_padding`.

### x_padding_header

Header name for padding when its placement is `header` or `queryInHeader`.
Default: `X-Padding`.

### x_padding_placement

Where to put padding when obfuscation mode is enabled: `cookie`, `header`,
`query`, or `queryInHeader` (default). `queryInHeader` serializes a URL with
the padding query parameter into the configured header.

### x_padding_method

Padding encoding: `repeat-x` (default) sends repeated `X` characters;
`tokenish` generates a browser-like Base62 token sized by HPACK Huffman length.

### uplink_http_method

HTTP method for stream uploads and packet uploads. It is normalized to upper
case and defaults to `POST`. `GET` is restricted as described under `mode`.

### session_id_placement

Where the session ID is sent: `path` (default), `query`, `header`, or `cookie`.
It identifies the download and upload requests that form one connection.

### session_id_key

Query, header, or cookie key for the session ID. It is unused with `path`.
Defaults are `x_session` for `query`/`cookie` and `X-Session` for `header`.

### session_id_table

Character table used to generate session IDs. It can be a custom ASCII string
or one of `ALPHABET`, `Alphabet`, `BASE36`, `Base62`, `HEX`, `alphabet`,
`base36`, `hex`, or `number`. Set `session_id_length` as well to activate it;
otherwise XHTTP uses a UUID-shaped session ID.

### session_id_length

Inclusive random length for IDs generated from `session_id_table`. It has no
effect without a non-empty table.

### seq_placement

Where `packet-up` sends its monotonically increasing packet sequence: `path`
(default), `query`, `header`, or `cookie`.

### seq_key

Query, header, or cookie key for the packet sequence. It is unused with
`path`. Defaults are `x_seq` for `query`/`cookie` and `X-Seq` for `header`.

### uplink_data_placement

Where `packet-up` carries packet payloads: `body` (default), `header`,
`cookie`, or `auto`. `header` and `cookie` Base64URL-encode and split the
payload; `auto` lets the server combine header, cookie, and body data. This
setting is not used by stream uploads.

### uplink_data_key

Base key for header or cookie packet payloads. Header chunks use
`<key>-0`, `<key>-1`, …; cookie chunks use `<key>_0`, `<key>_1`, …. Defaults:
`X-Data` for `header`/`auto` and `x_data` for `cookie`. It is unused for `body`.

### uplink_chunk_size

Inclusive encoded chunk-size range for header or cookie packet payloads.
Values below 64 are raised to 64. Defaults: `3000`–`4000` for `header`,
`2048`–`3072` for `cookie`, and `sc_max_each_post_bytes` otherwise.

### no_grpc_header

Do not add `Content-Type: application/grpc` to streaming upload requests.
Default: `false`.

### no_sse_header

Do not add `Content-Type: text/event-stream` to server download responses.
Default: `false`.

### sc_max_each_post_bytes

Inclusive maximum size of one `packet-up` request body. The server rejects
larger uploads. Default: `1000000` bytes. Keep client and server values
compatible.

### sc_min_posts_interval_ms

Inclusive minimum delay, in milliseconds, between `packet-up` requests.
Default: `30`–`30`. It is a client-side pacing control.

### sc_max_buffered_posts

Maximum number of out-of-order `packet-up` requests the server buffers while
waiting for the next sequence. Default: `30`; it must be at least `1`.

### sc_stream_up_server_secs

Inclusive interval, in seconds, for server keepalive padding on a stream-up
response when the request has a `Referer` header or padding obfuscation is
enabled. Default: `20`–`80`.

### server_max_header_bytes

Maximum HTTP request-header size accepted by the XHTTP server. Default: `8192`
bytes. A negative value is invalid.

### xmux

Controls client-side reuse of HTTP transports. Each range is selected when an
HTTP client is created; zero disables that limit. `max_connections` and
`max_concurrency` are mutually exclusive.

* `max_concurrency`: maximum logical XHTTP connections sharing one HTTP
  client.
* `max_connections`: maximum reusable HTTP clients in the pool.
* `c_max_reuse_times`: number of subsequent logical-connection reuses allowed
  for an HTTP client.
* `h_max_request_times`: total HTTP requests allowed for an HTTP client.
* `h_max_reusable_secs`: lifetime in seconds before an HTTP client is retired.
* `h_keep_alive_period`: HTTP client keepalive period in seconds; `0` disables
  it. Negative values are invalid.

### download_settings

Optional independent XHTTP target for the download GET request. Uploads still
use the enclosing target. It contains `server`, `server_port`, optional `tls`,
and every XHTTP field in this section except another `download_settings`.
`server` and `server_port` are required; nested `download_settings` is not
supported. Both targets must reach the same server-side XHTTP session.

```json
{
  "type": "xhttp",
  "path": "/upload",
  "download_settings": {
    "server": "download.example.com",
    "server_port": 443,
    "tls": {
      "enabled": true,
      "server_name": "download.example.com"
    },
    "path": "/download",
    "mode": "packet-up"
  }
}
```

`download_settings` embeds another XHTTP configuration, plus its `server`,
`server_port`, and optional `tls` settings.

### quic

HTTP/3 settings. Build Biao-Box with `with_quic` and set the enclosing inbound
or outbound TLS ALPN to exactly `h3`. This path requires standard TLS; uTLS and
REALITY are unavailable. The object uses the normal QUIC fields:
`idle_timeout`, `keep_alive_period`, `stream_receive_window`,
`connection_receive_window`, `max_concurrent_streams`, `initial_packet_size`,
and `disable_path_mtu_discovery`.

```json
{
  "type": "xhttp",
  "path": "/xhttp/",
  "quic": {
    "keep_alive_period": "15s",
    "max_concurrent_streams": 32
  }
}
```
