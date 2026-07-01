# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Portal is a lightweight transfer proxy for Minecraft: Bedrock Edition, written in Go. It sits between clients and one or more backend Bedrock servers, transferring players between them. This fork extends upstream Paroxity/portal with multi-version protocol translation (ViaVersion-style) and Oomph integration hooks.

## Build & Run

```powershell
# Build the example proxy binary
go build -o portal.exe ./examples

# Run it — creates config.json on first launch, then reads it
./portal.exe

# Protocol diagnostic CLI (packet-level round-trip tester)
go build -o protocol-tester.exe ./cmd/protocol-tester
./protocol-tester.exe -list
./protocol-tester.exe -client 1.26.2 -backend 1.26.20 -test-all
```

The `examples/main.go` binary is the actual runnable proxy — the root package is a library. There is no top-level `main`.

## Test

```powershell
go test ./...                        # full suite
go test ./protocol/...               # protocol translation tests only
go test -run TestXxx ./protocol/...  # single test
go test -race ./session/...          # race detector for the session package
```

Notable test areas: `protocol/` (bridge, path, catalog, discovery, bootstrap round-trips), `protocol/proto924/` (per-packet downgrade wrappers), and `session/debug_*_test.go` (debug-mode packet handling).

## Debug env vars

Set on the process before launching the proxy:

- `PORTAL_DEBUG_CONVERSION=1` — swap in `protocol.DebugCatalog()` which logs every packet conversion in the older protocol implementations to stderr.
- `PORTAL_DEBUG_CHUNKS=drop|empty|cap:N` — override `LevelChunk` handling for reproducing chunk-related client crashes (see `session/debug_chunk_mode.go`).

## Architecture

### Layers, top down

1. **`portal.Portal`** (`portal.go`) — the proxy façade. Owns the `minecraft.Listener`, `SessionStore`, `ServerRegistry`, `LoadBalancer`, `Whitelist`, and `protocol.Chain`. `Accept()` returns a fully-connected `*session.Session`.
2. **`session.Session`** (`session/session.go`) — one per connected player. Owns the client-side `*minecraft.Conn`, the backend `*minecraft.Conn`, and a `protocol.Bridge` for translating packets in both directions. Handles transfers between backends without disconnecting the client (dimension-swap trick in `session.Transfer`).
3. **`protocol.Chain`** (`protocol/registry.go`) — an ordered registry of `Descriptor` implementations (currently `proto924` = 1.26.2 and `proto975` = 1.26.20). Each descriptor implements `minecraft.Protocol` (packet pool, reader, writer) *and* an `Adapter` that upgrades one step and downgrades one step. Multi-hop translation is a walk over the sorted chain — this is deliberately ViaVersion-shaped so new protocol versions only need to describe their diff from the immediately newer version.
4. **`protocol.Bridge`** (`protocol/bridge.go`) — per-session pair of `Path`s (client↔backend). Each `Path.Apply` walks the chain via `Chain.ConvertBetween`.
5. **`socket`** (`socket/`) — optional TCP admin/RPC channel. External services authenticate with a shared secret and can register servers, query players, request transfers, and receive latency updates. Disabled when `network.communication.address` or `secret` is empty in config.

### Adding a new protocol version

1. Create `protocol/protoNNN/protocol.go` implementing `Descriptor`.
2. If the new version is *newer*, older protocols downgrade *to* the diff between themselves and the next version — so update the older adapter to know how to upgrade its packets *into* the new version's format (and downgrade back). Each protocol only owns its one-step transformation.
3. Register the protocol in `protocol/catalog.go` via `NewChain(...)`.
4. Add a `Downgrade`/`Upgrade` unit test — see `protocol/proto924/protocol_test.go` for the pattern.

### Backend protocol resolution

Per-server protocol comes from (in order): explicit `protocol_id` in config → `game_version` string lookup → cached `DetectedProtocol` from a prior successful dial → active probing across `Chain.CandidateIDsDescending()` when `discover_protocol: true` → chain's `Latest()` as the fallback. Logic lives in `session.resolveServerProtocol`.

### Server registration

Two mechanisms:
- **Config-declared** (`servers:` array in `config.json`) — registered at startup by `examples/main.go`. This is the default path in this fork.
- **Socket-registered** — external services connect to the communication port and send a `RegisterServer` packet. See `socket/handler_register_server.go`.

### Handler interface

`session.Handler` (`session/handler.go`) is the extension point for callers that embed portal as a library. It receives lifecycle callbacks (`HandleStartGame`, `HandleClientBoundPacket`, `HandleServerBoundPacket`, `HandleTransfer`, `HandleQuit`). Packets can be cancelled via `event.Context`. The default is `NopHandler`; the example proxy does not attach a custom one. When wiring a real integration (e.g. Oomph), set the handler via `Session.Handle(h)` — if `Options.AutoLogin` is `false`, the caller must set the handler *before* calling `Session.Login()` so the `HandleStartGame` mutation is applied.

### Load balancer

Two implementations in `session/load_balancer.go`: `SplitLoadBalancer` picks the server with the fewest players; `DefaultLoadBalancer` always returns a named server (or the first registered) — used when `load_balancer.enabled: false`.

## Fork notes

Upstream is `github.com/Paroxity/portal`. Divergences on this branch:

- Multi-version protocol translation (`protocol/`, `protocol/proto924/`, `protocol/proto975/`) — not present upstream.
- Config-driven server registration (`servers:` block, `LoadBalancer.Default`) alongside the original socket-based flow.
- Debug harnesses in `session/debug_*.go` and the `cmd/protocol-tester` CLI.
- Oomph integration commit on `master` (see `git log`).
