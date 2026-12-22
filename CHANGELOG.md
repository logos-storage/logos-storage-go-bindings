## v0.6.1 (2026-12-22)
### Notes

- Update Logos Storage Nim to v0.6.1
- Breaking: `NameRefresh` takes a signed name record. It doesn't read the record
  in the DHT any more
- Breaking: the name keys change. The node deletes the names published with v0.6.0.
  Publish them again to get their new name key
- Breaking: a second `DownloadInit` for the same cid returns an error while the first
  one searches the network
- Add `NameList`
- `DownloadCancel` stops the search of a `DownloadInit`
- CI: install `unzip` on Windows

## v0.6.0 (2026-12-07)
### Notes

- Update Logos Storage Nim to v0.6.0
- Breaking: the package compiles TinyCBOR, which the libstorage header needs.
  The `libs` folder must hold the `generated` and `tinycbor` folders of the release
  archive. `make fetch` puts them there
- Breaking: `Config.Network`, `Config.NoBootstrapNode`, `NetworkPreset` and `Network`
  are removed. Without `BootstrapNodes`, the node is not bootstrapped.
  `Nat` must then be `extip:<IP>`
- Breaking: a stopped node cannot start again. Destroy it and create a new one
- Breaking: an upload `ChunkSize` must be a power of two between 4 KiB and 512 KiB
- Breaking: `MixEnabled` doesn't make the node a DHT proxy any more.
  Set `DhtProxyServer` for that
- Breaking: after a context timeout, `UploadReader`, `UploadFile` and `DownloadStream`
  return `context.DeadlineExceeded`
- Add the names API: `NamePublish`, `NameStopPublishing`, `NameRefresh`, `NameResolve`,
  `NameIsKey` and `NameResolveKey`
- Add `Config.DhtProxyServer`
- Fix: `DownloadStream` returns the first error of the `Writer`
- Fix: in `UploadFile`, the `total` given to `OnProgress` is the number of bytes read so far
- `UploadFile` and `DownloadStream` get their progress from the libstorage events.
  `UploadFile` returns after the last progress call, and `DownloadStream` after the
  last chunk

## v0.5.3 (2026-10-12)
### Notes

- Update Logos Storage Nim to v0.5.3
- Breaking: `Config.DiscoveryPort` is removed
- Breaking: `TogglePrivateQueries` is removed. Use `Private` in the download
  and fetch options
- Breaking: a node with `MixEnabled` and `DhtMixProxies` no longer sends all
  its DHT queries through Mix. Only the calls that set `Private` use Mix
- Breaking: `DownloadManifest` takes a `DownloadManifestOptions` and `Fetch`
  takes a `FetchOptions`
- Breaking: `DebugInfo.ProviderAddresses` and `DebugInfo.DiscoveryAddresses`
  are removed
- Breaking: `Node` only has `PeerId`, `Addresses` and `LastSeen`
- Add `Private` to the download and fetch options to use the Mix transport
- Add `NoAdvertise` to the upload, download and fetch options
- Add `GetAdvertise` and `SetAdvertise`
- Add `Network` to read the name of the network preset
- Add `Config.AdvertiseContent`
- `Revision` returns the revision. It returned the version before

## v0.4.3 (2026-10-08)
### Notes

- Update Logos Storage Nim to v0.4.3
- Build: use the Logos Storage Nim release artifacts instead of the submodule.
  `make fetch` replaces `make update` and `make libstorage`
- `StoragePeerDebug` does not work with the release artifacts. They are built
  without `-d:storage_enable_api_debug_peers`
- CI: run the tests on Linux arm64 and Windows

## v0.4.2 (2026-08-06)
### Notes

- Update Logos Storage Nim to v0.4.2
- Breaking: `Nat` only accepts `auto` and `extip:<IP>`. The `any`, `none`, `upnp`
  and `pmp` values are gone
- Breaking: `NoBootstrapNode` now requires `Nat` to be set to `extip:<IP>`
- Breaking: `DebugInfo.AnnounceAddresses` is renamed to `DebugInfo.ProviderAddresses`
- Add `DebugInfo.DiscoveryAddresses`, `DebugInfo.Nat` and `DebugInfo.Connections`
- `New` returns an error instead of terminating the process when the
  configuration is invalid

## v0.4.1 (2026-08-06)
### Notes

- Update Logos Storage Nim to v0.4.1
- Breaking: `Config.ListenAddrs` is replaced by `Config.ListenIp` and
  `Config.ListenPort`
- Breaking: `Config.CacheSize` is removed
- Add `GetMetrics` to read the node metrics in the openmetrics format
- Add `TogglePrivateQueries` and the Mix configuration: `MixEnabled`,
  `MixPool`, `MixPoolJson` and `DhtMixProxies`
- Add `Network` to select a network preset (logos.test, logos.dev)
- Add `NoBootstrapNode` and `DhtProxyMaxInFlight`

## v0.3.2 (2026-03-18)
### Notes

- The version is now in sync with Logos Storage Nim’s version.

## v0.0.30 (2026-01-26)
### Notes

- Fix tests long path on Windows

## v0.0.29 (2026-01-26)
### Notes

- Fix: use Nat: "none" in recently added tests
- Build: small updates to dev env: debugging, gotestsum and makefile
- Chore: rename Codex to Logos

## v0.0.28 (2026-01-23)
### Notes

- chore: rename `Codex` to `Storage`

## v0.0.28 (2025-11-14)
### Notes

- fix: bump nim codex to prevent datastore lock when closing the Codex client
- fix: configuration duration for block-ttl, block-mi and int for num-threads

## v0.0.27 (2025-11-11)
### Notes

- Enhance release note in
- Bump nim-codex to prototype release branch

## v0.0.26 (2025-11-03)
### Notes

-  Bump `nim-codex` to prototype release branch

## v0.0.25 (2025-11-03)
### Notes

- Add `exists` to check the existence of a cid in the local store

## v0.0.24 (2025-10-30)
### Notes

- Return the standard context.Canceled when a context is cancelled

## v0.0.23 (2025-10-30)
### Notes

- Add context cancellation support
- Prevent segmentation fault when trying to stop and node not started

## v0.0.22 (2025-10-20)
### Notes

- Downgrade Go version requirement to 1.24.0

## v0.0.21 (2025-10-15)
### Notes

- Remove libs/ from @rpath

## v0.0.20 (2025-10-15)
### Notes

- Set default install_name for mac

## v0.0.19 (2025-10-15)
### Notes

- Bump nim-codex

## v0.0.18 (2025-10-15)
### Notes

- Bump nim-codex to specific `install_name` for macOS

## v0.0.17 (2025-10-15)
### Notes

- Bump nim-codex to produce dylib for macos

## v0.0.16 (2025-10-15)
### Notes

- Remove the CGO LDFLAGS flags in the source code to control them with env variables

## v0.0.15 (2025-10-14)
### Notes

- Export fields in upload and download struct
- Fix typo

## v0.0.13 (2025-10-14)
### Notes

- Fix Rust version during build

## v0.0.11 (2025-10-13)
### Notes

- Fix libcodex.h path
- Rename CodexNew to New
- Rename CodexConfig to Config

## v0.0.10 (2025-10-13)
### Notes

- First release

### Features

- Codex data info
- Upload using `reader`, `file` and `chunks`
- Download using `stream` and `chunks`
- P2P connect
- Peer info and debug info
