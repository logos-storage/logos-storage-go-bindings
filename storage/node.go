package storage

/*
   #include "bridge.h"
   #include <stdlib.h>
   #include <string.h>

   void libstorageNimMain(void);

   static void storage_host_init_once(void){
       static int done;
       if (!__atomic_exchange_n(&done, 1, __ATOMIC_SEQ_CST)) libstorageNimMain();
   }

   // resp must be set != NULL in case interest on retrieving data from the callback
   void callback(int ret, char* msg, size_t len, void* resp);

   static int cGoStorageNew(const char* configJson, void* resp) {
       return storage_ctx_create(configJson, onCreateReply, resp);
   }

   static int cGoStorageStart(void* storageCtx, void* resp) {
       return storage_ctx_start((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStorageStop(void* storageCtx, void* resp) {
       return storage_ctx_stop((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStorageDestroy(void* storageCtx) {
       return storage_ctx_destroy((StorageCtx*) storageCtx);
   }

   // storage_version and storage_revision return a buffer that the next call
   // on the same thread overwrites, so the caller gets a copy to free.
   static char* cGoStorageVersion(void) {
       const char* version = storage_version();
       return strdup(version != NULL ? version : "");
   }

   static char* cGoStorageRevision(void) {
       const char* revision = storage_revision();
       return strdup(revision != NULL ? revision : "");
   }

   static int cGoStorageRepo(void* storageCtx, void* resp) {
       return storage_ctx_repo((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStorageSpr(void* storageCtx, void* resp) {
       return storage_ctx_spr((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStoragePeerId(void* storageCtx, void* resp) {
       return storage_ctx_peer_id((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStorageGetMetrics(void* storageCtx, void* resp) {
       return storage_ctx_get_metrics((StorageCtx*) storageCtx, onStringReply, resp);
   }
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"unsafe"
)

type LogLevel string

const (
	TRACE  LogLevel = "trace"
	DEBUG  LogLevel = "debug"
	INFO   LogLevel = "info"
	NOTICE LogLevel = "notice"
	WARN   LogLevel = "warn"
	ERROR  LogLevel = "error"
	FATAL  LogLevel = "fatal"
)

type LogFormat string

const (
	LogFormatAuto     LogFormat = "auto"
	LogFormatColors   LogFormat = "colors"
	LogFormatNoColors LogFormat = "nocolors"
	LogFormatJSON     LogFormat = "json"
)

type RepoKind string

const (
	FS      RepoKind = "fs"
	SQLite  RepoKind = "sqlite"
	LevelDb RepoKind = "leveldb"
)

type Config struct {
	// Default: INFO
	LogLevel string `json:"log-level,omitempty"`

	// Specifies what kind of logs should be written to stdout
	// Default: auto
	LogFormat LogFormat `json:"log-format,omitempty"`

	// Enable the metrics server
	// Default: false
	MetricsEnabled bool `json:"metrics,omitempty"`

	// Listening address of the metrics server
	// Default: 127.0.0.1
	MetricsAddress string `json:"metrics-address,omitempty"`

	// Listening HTTP port of the metrics server
	// Default: 8008
	MetricsPort int `json:"metrics-port,omitempty"`

	// The directory where Logos Storage will store configuration and data
	// Default:
	// $HOME\AppData\Roaming\Storage on Windows
	// $HOME/Library/Application Support/Storage on macOS
	// $HOME/.cache/storage on Linux
	DataDir string `json:"data-dir,omitempty"`

	// IP address to listen on for remote peer connections (ipv4 or ipv6)
	// Default: 0.0.0.0
	ListenIp string `json:"listen-ip,omitempty"`

	// TCP port to listen on for remote peer connections
	// Default: 0 (random free port)
	ListenPort int `json:"listen-port,omitempty"`

	// Specify method to use for determining public address.
	// Must be one of: auto, extip:<IP>
	// auto requires BootstrapNodes.
	// Default: auto
	Nat string `json:"nat,omitempty"`

	// Source of network (secp256k1) private key file path or name
	// Default: "key"
	NetPrivKeyFile string `json:"net-privkey,omitempty"`

	// Specifies one or more bootstrap nodes to use when connecting to the network.
	// Without bootstrap nodes, the node is not bootstrapped.
	// Nat must then be set to extip:<IP>.
	BootstrapNodes []string `json:"bootstrap-node,omitempty"`

	// The maximum number of peers to connect to.
	// Default: 160
	MaxPeers int `json:"max-peers,omitempty"`

	// Number of worker threads (\"0\" = use as many threads as there are CPU cores available)
	// Default: 0
	NumThreads int `json:"num-threads,omitempty"`

	// Node agent string which is used as identifier in network
	// Default: "Logos Storage"
	AgentString string `json:"agent-string,omitempty"`

	// Backend for main repo store (fs, sqlite, leveldb)
	// Default: fs
	RepoKind RepoKind `json:"repo-kind,omitempty"`

	// The size of the total storage quota dedicated to the node
	// Default: 20 GiBs
	StorageQuota int `json:"storage-quota,omitempty"`

	// Default block timeout in seconds - 0 disables the ttl
	// Default: 30 days
	BlockTtl string `json:"block-ttl,omitempty"`

	// Time interval in seconds - determines frequency of block
	// maintenance cycle: how often blocks are checked for expiration and cleanup
	// Default: 10 minutes
	BlockMaintenanceInterval string `json:"block-mi,omitempty"`

	// Number of blocks to check every maintenance cycle
	// Default: 1000
	BlockMaintenanceNumberOfBlocks int `json:"block-mn,omitempty"`

	// Number of times to retry fetching a block before giving up
	// Default: 3000
	BlockRetries int `json:"block-retries,omitempty"`

	// Announce the content to the DHT and become a provider for this content.
	// When false, the node announces nothing to the DHT, whatever the
	// setting of each dataset (see SetAdvertise).
	// Omit to use the default.
	// Default: true
	AdvertiseContent *bool `json:"advertise-content,omitempty"`

	// Default: "" (no log file)
	LogFile string `json:"log-file,omitempty"`

	// Enable the Mix protocol: DHT provider lookups can be routed through
	// the DhtMixProxies, which hides the requester's identity from the proxy.
	// Mix is only used by the download and fetch calls that set Private.
	// Default: false
	MixEnabled bool `json:"mix-enabled,omitempty"`

	// Path to the Mix relay pool JSON file.
	MixPool string `json:"mix-pool,omitempty"`

	// Inline JSON content of the Mix relay pool.
	// Takes precedence over MixPool when non-empty.
	MixPoolJson string `json:"mix-pool-json,omitempty"`

	// Peers used as dht-proxy destinations when Mix is enabled.
	DhtMixProxies []string `json:"dht-mix-proxy,omitempty"`

	// Max concurrent DHT proxy lookups handled by this node.
	// It is used only with DhtProxyServer.
	// Omit to use the protocol default.
	DhtProxyMaxInFlight *int `json:"dht-proxy-max-inflight,omitempty"`

	// Enable the DHT proxy server: the node answers the DHT lookups that
	// other nodes send over Mix.
	// It requires Nat to be extip:<IP>.
	// Default: false
	DhtProxyServer bool `json:"dht-proxy-server,omitempty"`
}

type StorageNode struct {
	ctx    unsafe.Pointer
	events *nodeEvents
}

type ChunkSize int

func (c ChunkSize) valOrDefault() int {
	if c == 0 {
		return defaultBlockSize
	}

	return int(c)
}

func (c ChunkSize) toSizeT() C.size_t {
	return C.size_t(c.valOrDefault())
}

// New creates a new Logos Storage node with the provided configuration.
// The node is not started automatically; you need to call StorageStart
// to start it.
// It returns a Logos Storage node that can be used to interact
// with the Logos Storage network.
func New(config Config) (*StorageNode, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	jsonConfig, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}

	cJsonConfig := C.CString(string(jsonConfig))
	defer C.free(unsafe.Pointer(cJsonConfig))

	// The callback fires even when the call fails, so we always wait for it.
	C.cGoStorageNew(cJsonConfig, bridge.resp)

	if _, err := bridge.wait(); err != nil {
		return nil, err
	}

	ctx := unsafe.Pointer((*C.Resp)(bridge.resp).ctx)

	events, err := listenEvents(ctx)
	if err != nil {
		if C.cGoStorageDestroy(ctx) == C.RET_OK {
			events.free()
		}

		return nil, err
	}

	return &StorageNode{ctx: ctx, events: events}, nil
}

// Start starts the Logos Storage node.
func (node StorageNode) Start() error {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageStart(node.ctx, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageStart")
	}

	_, err := bridge.wait()
	return err
}

// StartAsync is the asynchronous version of Start.
func (node StorageNode) StartAsync(onDone func(error)) {
	go func() {
		err := node.Start()
		onDone(err)
	}()
}

// Stop stops the Logos Storage node.
// A stopped node cannot start again: destroy it and create a new one.
func (node StorageNode) Stop() error {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageStop(node.ctx, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageStop")
	}

	_, err := bridge.wait()
	return err
}

// Destroy destroys the Logos Storage node, freeing all resources.
// Destroy stops the node first when it is running.
// Destroy doesn't report a failure to close the node: libstorage only logs it.
// A destroyed node cannot be used again, even when Destroy returns an error.
func (node StorageNode) Destroy() error {
	// The destroy function asks the worker thread to stop and close the node,
	// and waits for it.
	if ret := C.cGoStorageDestroy(node.ctx); ret != C.RET_OK {
		return fmt.Errorf("failed the call to cGoStorageDestroy returned code %d", ret)
	}

	// The node doesn't send any event after a successful destroy.
	node.events.free()

	return nil
}

// Version returns the version of the Logos Storage node.
func (node StorageNode) Version() string {
	cStr := C.cGoStorageVersion()
	defer C.free(unsafe.Pointer(cStr))

	return C.GoString(cStr)
}

func (node StorageNode) Revision() string {
	cStr := C.cGoStorageRevision()
	defer C.free(unsafe.Pointer(cStr))

	return C.GoString(cStr)
}

// Repo returns the path of the data dir folder.
func (node StorageNode) Repo() (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageRepo(node.ctx, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageRepo")
	}

	return bridge.wait()
}

func (node StorageNode) Spr() (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageSpr(node.ctx, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageSpr")
	}

	return bridge.wait()
}

func (node StorageNode) PeerId() (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStoragePeerId(node.ctx, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStoragePeerId")
	}

	return bridge.wait()
}

// GetMetrics returns the node metrics in the Logos openmetrics-compatible
// format (https://github.com/logos-co/openmetrics-module).
func (node StorageNode) GetMetrics() (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageGetMetrics(node.ctx, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageGetMetrics")
	}

	return bridge.wait()
}
