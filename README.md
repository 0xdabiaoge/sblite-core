# Biao-Box

**Biao-Box** is an independently maintained derivative of [sing-box](https://github.com/SagerNet/sing-box), based on upstream tag **v1.14.7**.

The source code in this repository comes from [SagerNet/sing-box](https://github.com/SagerNet/sing-box) v1.14.7, plus the fork-specific changes described below.

This repository is **not** an official SagerNet/sing-box release. It is not affiliated with, endorsed by, or associated with the upstream project. Per the upstream license, this derivative work does not use “sing-box” as its product name and does not imply official association.

The current Biao-Box version is **1.0.1**. This is the fork’s product version, not the upstream sing-box version; `biao-box version` prints `Biao-Box version 1.0.1`. The code is still based on official sing-box **v1.14.7**. Version 1.0.1 aligns REALITY client key extraction with current Xray: the ClientHello keeps the chrome fingerprint’s X25519MLKEM768 share, and the REALITY auth key is derived from the standalone X25519 share, falling back to the X25519 half of the hybrid share. The Go module path remains `github.com/sagernet/sing-box` so existing import paths and the `cmd/sing-box` entrypoint still build. The product name, `version` output, and release assets use **Biao-Box** / `biao-box`. The GitHub repository name is still `sblite-core`.

## Fork changes

This release adds an **XHTTP** (formerly SplitHTTP) V2Ray transport, so the core can terminate and dial **VLESS + XHTTP + Reality** — a combination official sing-box 1.14.7 does not support.

- Transport type: `xhttp`. The legacy name `splithttp` is accepted when reading config and always written as `xhttp`.
- Modes: `packet-up`, `stream-up`, `stream-one`. Server `mode: auto` accepts all three (`stream-up` also accepts `stream-one`).
- Recommended first deployment: server `mode: auto`, client `mode: stream-one`.
- Reality uses inner ALPN `h2`. Leave `users[].flow` empty; do not combine with Vision or mux.
- Common extras such as `path`, `host`, `mode`, `headers`, padding, `no_grpc_header`, and `xmux` are supported. HTTP/3 is available in `with_quic` builds with standard TLS, but cannot be combined with Reality or uTLS.
- Configuration reference: [docs/xhttp.md](docs/xhttp.md) / [docs/xhttp.zh.md](docs/xhttp.zh.md)

Example inbound:

```json
{
  "type": "vless",
  "listen": "::",
  "listen_port": 443,
  "users": [{ "uuid": "<uuid>", "flow": "" }],
  "tls": {
    "enabled": true,
    "server_name": "www.example.com",
    "reality": {
      "enabled": true,
      "handshake": { "server": "www.example.com", "server_port": 443 },
      "private_key": "<keypair>",
      "short_id": ["<hex>"]
    }
  },
  "transport": {
    "type": "xhttp",
    "path": "/yourpath",
    "mode": "auto"
  }
}
```

Official sing-box builds cannot start this inbound. Clients such as Xray, v2rayN, Mihomo, and Clash Verge (Mihomo core) can use `network: xhttp` with `mode: stream-one`.

The XHTTP wire protocol follows Xray-core's `transport/internet/splithttp` (Mozilla Public License 2.0). The implementation in this fork was adapted to sing-box v1.14.7 interfaces from the community work in [SagerNet/sing-box#4326](https://github.com/SagerNet/sing-box/pull/4326) and [flyzstu/xhttp-box](https://github.com/flyzstu/xhttp-box). It is not an official SagerNet or XTLS component.

## Baseline

- Upstream repository: https://github.com/SagerNet/sing-box
- Baseline tag: `v1.14.7` (`36c518d82febfc36a2ce65ab5557ab14948e9afa`)
- Biao-Box version / tag: `1.0.1` / `v1.0.1`
- Go version: 1.26.0 (builds on this tree have also been compiled with Go 1.27)

## Build

Use the same default tags as official Linux releases of sing-box, including `with_utls` (required for Reality) and `with_quic`:

```bash
TAGS=$(cat release/DEFAULT_BUILD_TAGS_OTHERS)
LDFLAGS=$(cat release/LDFLAGS)
GOTOOLCHAIN=local go build -trimpath \
  -ldflags "-X 'github.com/sagernet/sing-box/constant.Version=1.0.1' ${LDFLAGS} -s -w -buildid=" \
  -tags "$TAGS" -o biao-box ./cmd/sing-box
./biao-box version
./biao-box generate reality-keypair
```

`make build` still produces a `sing-box` binary from the upstream `cmd/sing-box` layout. Prefer naming release artifacts `biao-box`.

## Documentation

Upstream protocol and configuration documentation can still be used as a reference for behavior inherited from sing-box 1.14.7:

https://sing-box.sagernet.org

That site is the official documentation of upstream sing-box, not of Biao-Box. Fork-specific XHTTP behavior is documented in this repository. Inherited pages under `docs/` describe configuration that this fork still shares; they are not an official SagerNet site.

## License

The `LICENSE` file is kept unchanged from upstream. It is the GNU General Public License v3 or later, plus an additional restriction that no derivative work may use the upstream name or imply association without prior consent.

```
Copyright (C) 2022 by nekohasekai <contact-sagernet@sekai.icu>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.

In addition, no derivative work may use the name or imply association
with this application without prior consent.
```

XHTTP protocol behavior is compatible with Xray-core's XHTTP/SplitHTTP implementation, which is licensed under the Mozilla Public License 2.0. See https://github.com/XTLS/Xray-core and that project's license for the upstream protocol sources. This repository does not copy Xray source files verbatim.
