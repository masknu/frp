# Rebase Guide for feature/stcp-sudp-only

This guide helps AI code agents (Claude Code, GitHub Copilot, etc.) and developers rebase this feature branch onto future upstream `dev` branches.

## Branch Purpose

This is a **stripped-down AV-safe build** of FRP containing **TCP, UDP, STCP, and SUDP proxy types** with TCP and QUIC transports. Features that commonly trigger antivirus heuristic detections have been removed. The default `loginFailExit` is set to `false` so frpc always retries connecting.

## What Was Removed and Why

### Removed Features (trigger AV heuristics)

| Feature | Reason | Files/Dirs Deleted |
|---------|--------|--------------------|
| NAT Hole Punching (XTCP) | NAT traversal / hole punching triggers AV | `pkg/nathole/`, `client/proxy/xtcp.go`, `client/visitor/xtcp.go`, `server/proxy/xtcp.go` |
| SSH Tunnel Gateway | SSH server creation triggers AV | `pkg/ssh/` |
| Virtual Network (TUN) | TUN device creation triggers AV | `pkg/vnet/`, `pkg/plugin/client/virtual_net.go`, `pkg/plugin/visitor/virtual_net.go` |
| SOCKS5 Proxy Plugin | SOCKS proxy triggers AV | `pkg/plugin/client/socks5.go` |
| HTTP Proxy Plugin | HTTP proxy triggers AV | `pkg/plugin/client/http_proxy.go` |
| HTTP/HTTPS Proxy Types | Vhost proxying triggers AV | `server/proxy/http.go`, `server/proxy/https.go` |
| TCPMUX Proxy Type | TCP multiplexing proxy triggers AV | `server/proxy/tcpmux.go` |
| KCP Transport | KCP protocol triggers AV | `pkg/util/net/kcp.go` |
| WebSocket Transport | WebSocket tunneling triggers AV | `pkg/util/net/websocket.go` |
| OIDC Authentication | Removed to simplify, not AV-related | `pkg/auth/oidc.go` |
| ExecSource (token from subprocess) | Command execution triggers AV | Removed from `pkg/config/v1/value_source.go` |
| Web Dashboard & Admin API | Unnecessary, reduces attack surface | `server/api_router.go`, `client/api_router.go`, `cmd/frpc/sub/admin.go` |
| TLS-stripping plugins | TLS stripping triggers AV | `pkg/plugin/client/tls2raw.go`, `pkg/plugin/client/https2http.go`, etc. |
| Legacy INI config | Unnecessary complexity | `pkg/config/legacy/` |

### What We Kept

- **TCP proxy** (server + client) for basic TCP port forwarding
- **UDP proxy** (server + client) for basic UDP port forwarding
- **STCP proxy** (server + client + visitor) with secretKey, encryption/compression
- **SUDP proxy** (server + client + visitor) with secretKey, encryption/compression
- **Auth additionalScopes** (`HeartBeats`, `NewWorkConns`) for signing work connections and heartbeats
- **TCP transport** (default, with TLS support)
- **QUIC transport** (server listener + client connector)
- **Token authentication** (`pkg/auth/token.go`)
- **yamux multiplexing** (used by TCP transport)
- **Core message protocol** (`pkg/msg/`)
- **Server visitor manager** (`server/visitor/`)
- **Per-proxy encryption** (`libio.WithEncryption` / `libio.WithCompression`)
- **Standard TLS** (loading certs from files)
- **Server HTTP plugins** (hook plugins - lightweight, not AV-flagged)
- **YAML config support**

## Upstream Features That Can Be Safely Re-added

- Bug fixes to STCP/SUDP proxy logic
- Improvements to core transport (TCP, QUIC, TLS)
- Token auth improvements
- Message protocol changes in `pkg/msg/`
- Server plugin system improvements
- Config parsing improvements
- Logging improvements
- yamux/multiplexing improvements

## Upstream Features That MUST NOT Be Re-added

- SSH tunnel gateway (`pkg/ssh/`)
- NAT hole punching / XTCP (`pkg/nathole/`)
- SOCKS5 proxy plugin
- HTTP proxy plugin
- TUN/vnet virtual networking (`pkg/vnet/`)
- Command execution (ExecSource)
- TLS stripping plugins (tls2raw, https2http, etc.)
- KCP transport
- WebSocket transport
- TCP/UDP/HTTP/HTTPS/TCPMUX proxy types

## Rebase Strategy

### General Approach

1. Rebase onto upstream `dev`: `git rebase upstream/dev`
2. **Accept upstream changes** to files we kept (STCP, SUDP, core transport, auth, msg)
3. **Reject upstream changes** that re-add removed features
4. Verify with `go build -tags noweb ./cmd/frpc/ && go build -tags noweb ./cmd/frps/`

### Key Conflict Files

| File | Strategy |
|------|----------|
| `server/service.go` | Keep our stripped version. Only accept upstream changes to TCP/QUIC listener setup, TLS handling, and connection dispatch. Reject KCP, WebSocket, SSH, vhost, dashboard additions. |
| `client/service.go` | Keep our stripped version. Only accept upstream changes to login/reconnect logic. Reject vnet, web server additions. |
| `client/connector.go` | Keep our stripped version. Only accept changes to TCP/QUIC connection logic. Reject websocket/wss/kcp. |
| `pkg/config/v1/proxy.go` | Keep TCP/UDP/STCP/SUDP in `proxyConfigTypeMap`. Accept upstream changes to `ProxyBaseConfig`. Reject HTTP/HTTPS/TCPMUX/XTCP proxy type registrations. |
| `pkg/config/v1/visitor.go` | Keep only STCP/SUDP in `visitorConfigTypeMap`. Reject XTCP re-addition. |
| `pkg/config/v1/server.go` | Keep stripped `ServerConfig`. Accept changes to transport/auth fields. Reject KCP, vhost, SSH, dashboard fields. |
| `pkg/config/v1/client.go` | Keep stripped `ClientCommonConfig`. Accept transport/auth changes. Reject NatHoleSTUNServer, VirtualNet, WebServer. |
| `server/controller/resource.go` | Keep stripped `ResourceController`. Reject group controllers, vhost, nathole. |
| `pkg/config/v1/proxy_plugin.go` | Keep empty plugin map. Reject all plugin re-additions. |

### After Rebase

1. `go build -tags noweb ./cmd/frpc/` - must succeed
2. `go build -tags noweb ./cmd/frps/` - must succeed
3. `go mod tidy` - clean up dependencies
4. Run STCP/SUDP e2e tests if available

## Build Commands

```bash
# Build with noweb tag (no web dashboard assets needed)
go build -tags noweb -o bin/frpc ./cmd/frpc/
go build -tags noweb -o bin/frps ./cmd/frps/

# Run STCP + SUDP e2e tests
ginkgo -v -focus "STCP|SUDP" ./test/e2e/... -- \
  -frpc-path=./bin/frpc -frps-path=./bin/frps -log-level=debug
```
