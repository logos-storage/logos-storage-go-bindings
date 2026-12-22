# Logos Storage Go Bindings

This repository provides Go bindings for the Logos Stroage library, enabling seamless integration with Go projects.

## Usage

Include in your Go project:

```sh
go get github.com/logos-storage/logos-storage-go-bindings
```

Then the easiest way is to download our prebuilt artifacts and configure your project.
You can use this `Makefile` (or integrates the commands in your build process):

```makefile
# Path configuration
LIBS_DIR := $(abspath ./libs)
CGO_CFLAGS  := -I$(LIBS_DIR)
CGO_LDFLAGS := -L$(LIBS_DIR) -lstorage -Wl,-rpath,$(LIBS_DIR)

# Fetch configuration

# Windows defines OS=Windows_NT in the environment
ifeq ($(OS),Windows_NT)
  OS := windows
endif

OS ?= $(shell go env GOOS)
ARCH ?= $(shell go env GOARCH)
VERSION := v0.6.1
DOWNLOAD_URL := https://github.com/logos-storage/logos-storage-nim/releases/download/$(VERSION)/libstorage-$(OS)-$(ARCH)-$(VERSION).zip

# Edit your binary name here
ifeq ($(OS),windows)
  BIN_NAME := example.exe
else
  BIN_NAME := example
endif

fetch:
	@echo "Fetching libstorage from $(DOWNLOAD_URL)"
	curl -fSL -o $(LIBS_DIR).zip $(DOWNLOAD_URL)
	rm -Rf $(LIBS_DIR)/*
	unzip -o -qq $(LIBS_DIR).zip -d $(LIBS_DIR)
	rm -f $(LIBS_DIR).zip

build:
	CGO_ENABLED=1 CGO_CFLAGS="$(CGO_CFLAGS)" CGO_LDFLAGS="$(CGO_LDFLAGS)" go build -o $(BIN_NAME) main.go

clean:
	rm -f $(BIN_NAME)
	rm -Rf $(LIBS_DIR)/*
```

First you need to `fetch` the artifacts. The OS and the architecture come from `go env`:

```sh
make fetch
```

The artifacts exist for `linux` (`amd64` and `arm64`), `darwin` (`arm64`) and `windows` (`amd64`).
To fetch the artifacts of another platform, pass `OS` and `ARCH`:

```sh
make fetch OS=darwin ARCH=arm64
```

Then you can build your project using:

```sh
make build
```

That's it!

For an example on how to use this package, please take a look at our [example-go-bindings](https://github.com/logos-storage/logos-storage-go-bindings-example) repo.

## Development

This repo uses the same prebuilt artifacts. Clone it, then fetch the library:

```sh
make fetch
```

The library, its headers and the TinyCBOR sources are stored in the `libs` folder. The version is set by `VERSION` in the `Makefile`.
The package compiles the TinyCBOR sources itself: the generated header of libstorage needs them.

To use a library you built yourself, put the library, `libstorage.h`, the `generated` folder and the `tinycbor` folder in the `libs` folder instead.
`make fetch` and `make clean` empty this folder.

On Windows, add the `libs` folder to your `PATH` before you run the tests.

To run the test, you have to make sure you have `gotestsum` installed on your system, e.g.:

```sh
go install gotest.tools/gotestsum@latest
```

Then you can run the tests as follows.

To run all the tests:

```sh
make test
```

To run selected test only:

```sh
make test "TestDownloadManifest$"
```

> We use `$` to make sure we run only the `TestDownloadManifest` test.
> Without `$` we would run all the tests starting with `TestDownloadManifest` and
> so also `TestDownloadManifestWithNotExistingCid`
>

If you need to pass more arguments to the underlying `go test` (`gotestsum` passes
everything after `--` to `go test`), you can use: `test-with-params` make target, e.g.:

```sh
make test-with-params ARGS='-run "TestDownloadManifest$$" -count=2'
```

> Here, we use double escape `$$` instead of just `$`, otherwise make
> will interpret `$` as a make variable inside `ARGS`. 

Now the module is ready for use in your project.

The release process is defined [here](./RELEASE.md).

## API

### Init

First you need to create a Logos Storage node:

```go
dataDir := "..."
node, err := New(Config{
   DataDir:        dataDir,
   BlockRetries:   10,
   BootstrapNodes: []string{"spr:..."},
})
/// ....
err := node.Destroy()
```

The `Config` object provides several options to configure your node. You should at least
adjust the `DataDir` folder and the `BlockRetries` setting to avoid long retrieval times when
the data is unavailable.
Without `BootstrapNodes`, `Nat` must be `extip:<IP>`.

When you are done with your node, you **have to** call `Destroy` method to free resources.

### Start / Stop

use `Start` method to start your node. `Destroy` stops the node first when it is running.
A stopped node cannot start again: destroy it and create a new one.

```go
err := node.Start()
err := node.Stop()
err := node.Destroy()
```

### Info

You can get the version and revision without starting the node:

```go
version := node.Version()
revision := node.Revision()
```

Other information is available after the node is started:

```go
spr, err := node.Spr()
peerId, err := node.PeerId()
```

### Upload

There are 3 strategies for uploading: `reader`, `file` or `chunks`. Each one requires its own upload session.

#### reader

The `reader` strategy is the easiest option when you already have a Go `Reader`.
It handles creating the upload session and cancels it if an error occurs.

The `filepath` should contain the data’s name with its extension, because Logos Storage uses that to
infer the MIME type.

An `onProgress` callback is available to receive progress updates and notify the user.
The total size of the reader is determined via `stat` when it wraps a file, or from the buffer length otherwise.
From there, the callback can compute and report the percentage complete.

The `UploadReader` returns the cid of the content uploaded.

```go
buf := bytes.NewBuffer([]byte("Hello World!"))
onProgress := func(read, total int, percent float64, err error) {
   // Do something with the data
}
ctx := context.Background()
cid, err := storage.UploadReader(ctx, UploadOptions{Filepath: "hello.txt", OnProgress: onProgress}, buf)
```

#### file

The `file` strategy allows you to upload a file on Logos Storage using the path.
It handles creating the upload session and cancels it if an error occurs.

The `onProgress` callback is the same as for `reader` strategy.

The `UploadFile` returns the cid of the content uploaded.

```go
onProgress := func(read, total int, percent float64, err error) {
   // Do something with the data
}
ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
defer cancel()
cid, err := storage.UploadFile(ctx, UploadOptions{Filepath: "./testdata/hello.txt", OnProgress: onProgress})
```

#### chunks

The `chunks` strategy allows you to manage the upload by yourself. It requires more code
but provides more flexibility. You have to create the upload session, send the chunks
and then finalize to get the cid.

```go
sessionId, err := storage.UploadInit(&UploadOptions{Filepath: "hello.txt"})

err = storage.UploadChunk(sessionId, []byte("Hello "))

err = storage.UploadChunk(sessionId, []byte("World!"))

cid, err := storage.UploadFinalize(sessionId)
```

Using this strategy, you can handle resumable uploads and cancel the upload
whenever you want!

### Download

When you receive a cid, you can download the `Manifest` to get information about the data:

```go
manifest, err := storage.DownloadManifest(cid, DownloadManifestOptions{})
```

It is not mandatory for downloading the data but it is really useful.

There are 2 strategies for downloading: `stream` and `chunks`.

#### stream

The `stream` strategy is the easiest to use.

It provides an `onProgress` callback to receive progress updates and notify the user.
The percentage is calculated from the `datasetSize` (taken from the manifest).
If you don’t provide it, you can enable `datasetSizeAuto` so `DownloadStream` fetches the
manifest first and uses its `datasetSize`.

You can pass a `writer` and/or a `filepath` as destinations. They are not mutually exclusive,
letting you write the content to two places for the same download.

```go
opt := DownloadStreamOptions{
   Writer:      f,
   DatasetSize: len,
   Filepath:    "testdata/hello.downloaded.writer.txt",
   OnProgress: func(read, total int, percent float64, err error) {
      // Handle progress
   },
}
ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
defer cancel()
err := storage.DownloadStream(ctx, cid, opt)
```

#### chunks

The `chunks` strategy allows to manage the download by yourself. It requires more code
but provide more flexibility.

This strategy **assumes you already know the total size to download** (from the manifest).
After you believe all chunks have been retrieved, you **must** call `DownloadCancel`
to terminate the download session.

```go
cid := "..."
err := storage.DownloadInit(cid, DownloadInitOptions{})
chunk, err := storage.DownloadChunk(cid)
err := storage.DownloadCancel(cid)
```

Using this strategy, you can handle resumable downloads and cancel the download
whenever you want !

### Storage

Several methods are available to manage the data on your node:

```go
manifests, err := node.Manifests()
space, err := node.Space()

cid := "..."
err := node.Delete(cid)
manifest, err := node.Fetch(cid, FetchOptions{})
```

The `Fetch` method downloads remote data into your local node.

### Advertise

By default, a dataset is announced to the DHT and served to other peers.
Set `NoAdvertise` in the upload, download or fetch options to keep it on your node only:

```go
cid, err := node.UploadFile(ctx, UploadOptions{Filepath: "./testdata/hello.txt", NoAdvertise: true})
```

`NoAdvertise` is ignored by a download or a fetch when the manifest is already on your node.

You can read and change this later:

```go
advertised, err := node.GetAdvertise(cid)
err := node.SetAdvertise(cid, true)
```

### Private download

Set `Private` in the download or fetch options to go through the Mix transport.
The node must be configured with Mix (`MixEnabled`), otherwise the call fails.

```go
manifest, err := storage.DownloadManifest(cid, DownloadManifestOptions{Private: true})
err := storage.DownloadStream(ctx, cid, DownloadStreamOptions{Private: true})
```

### Names

A name points a key in the DHT to a dataset cid. The node signs its names with its own private key.

```go
nameKey, err := node.NamePublish("my-label", cid, 0)
resolved, err := node.NameResolve(nameKey)
resolved, err := node.NameResolveKey(peerId, "my-label")
names, err := node.NameList()
```

`NamePublish` returns the name key. A `seqnum` of 0 means the current Unix time.
`NameResolve` and `NameResolveKey` return an empty string when the DHT doesn't have the name.
The name record expires after 8 hours. The node advertises it again every 4 hours, until you call `NameStopPublishing`.

`NameList` returns the names the node publishes.
`NameRefresh` advertises a name record signed with another key, for example the key of a CI.
The `name_record` tool of Logos Storage Nim signs this record.
`NameIsKey` tells if a string is a name key.

### P2P

You can connect to a node using the `peerId` or the `listenAddresses`:

```go
peerId := "..."
addrs := []string{"..."}
err := node.Connect(peerId, addrs)
```

### Debug

Several methods are available to debug your node:

```go
// Get node info
info, err := node.Debug()

// Update the chronicles level log on runtime
err := node.UpdateLogLevel("DEBUG")

peerId := "..."
record, err := node.StoragePeerDebug(peerId)
```

`StoragePeerDebug` is only available if you built with `-d:storage_enable_api_debug_peers=true` flag.
The prebuilt artifacts are built without this flag.

### Context and cancellation

Go contexts are exposed only on the long-running operations as `UploadReader`, `UploadFile`, and `DownloadStream`. If the
context is cancelled, those methods cancel the active upload or download. Short lived API calls don’t take a context
because they usually finish before a cancellation signal could matter.

`UploadFile` with an `onProgress` callback and `DownloadStream` wait for events of libstorage.
libstorage drops events when its event queue is full. Then these methods wait until the context
is cancelled, so pass a context that can be cancelled, e.g. with a timeout.
