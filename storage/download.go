package storage

/*
   #include "bridge.h"
   #include <stdlib.h>

   static int cGoStorageDownloadInit(void* storageCtx, char* cid, size_t chunkSize, bool local, bool isPrivate, bool advertise, void* resp) {
      return storage_ctx_download_init((StorageCtx*) storageCtx, cid, chunkSize, local, isPrivate, advertise, onStringReply, resp);
   }

   static int cGoStorageDownloadChunk(void* storageCtx, char* cid, void* resp) {
      return storage_ctx_download_chunk((StorageCtx*) storageCtx, cid, onBytesReply, resp);
   }

   static int cGoStorageDownloadStream(void* storageCtx, char* cid, size_t chunkSize, const char* filepath, void* resp) {
      return storage_ctx_download_stream((StorageCtx*) storageCtx, cid, chunkSize, filepath, onStringReply, resp);
   }

   static int cGoStorageDownloadCancel(void* storageCtx, char* cid, void* resp) {
      return storage_ctx_download_cancel((StorageCtx*) storageCtx, cid, onStringReply, resp);
   }

   static int cGoStorageDownloadManifest(void* storageCtx, char* cid, bool isPrivate, bool advertise, void* resp) {
      return storage_ctx_download_manifest((StorageCtx*) storageCtx, cid, isPrivate, advertise, onStringReply, resp);
   }
*/
import "C"
import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"unsafe"
)

type OnDownloadProgressFunc func(read, total int, percent float64, err error)

// DownloadStreamOptions is used to download a file
// in a streaming manner in Logos Storage.
type DownloadStreamOptions struct {
	// Filepath is the path destination used by DownloadStream.
	// If it is set, the content will be written into the specified
	// path.
	Filepath string

	// ChunkSize is the size of each downloaded chunk. Default is to 64 KB.
	ChunkSize ChunkSize

	// OnProgress is a callback function that is called after each chunk is download with:
	//   - read: the number of bytes downloaded for the last chunk.
	//   - total: the total number of bytes downloaded so far.
	//   - percent: the percentage of the total file size that has been downloaded. It is
	//     determined from `datasetSize`.
	//   - err: an error, if one occurred.
	OnProgress OnDownloadProgressFunc

	// Writer is the path destination used by DownloadStream.
	// If it is set, the content will be written into the specified
	// Writer.
	Writer io.Writer

	// Local defines the way to download the content.
	// If true, the content will be downloaded from the
	// Local node.
	// If false (default), the content will be downloaded
	// from the network.
	Local bool

	// Private, if true, the download goes through the Mix transport.
	// An existing download session for the same cid must use the same value.
	Private bool

	// NoAdvertise, if true, the dataset is neither announced to the DHT
	// nor served to other peers.
	// It is ignored when the manifest is already in the local node,
	// use SetAdvertise instead.
	NoAdvertise bool

	// DatasetSize is the total size of the dataset being downloaded.
	DatasetSize int

	// DatasetSizeAuto if true, will fetch the manifest before starting
	// the downloaded to retrive the size of the data.
	DatasetSizeAuto bool
}

// DownloadInitOptions is used to create a download session.
type DownloadInitOptions struct {
	// Local defines the way to download the content.
	// If true, the content will be downloaded from the
	// local node.
	// If false (default), the content will be downloaded
	// from the network.
	Local bool

	// Private, if true, the download goes through the Mix transport.
	// An existing download session for the same cid must use the same value.
	Private bool

	// NoAdvertise, if true, the dataset is neither announced to the DHT
	// nor served to other peers.
	// It is ignored when the manifest is already in the local node,
	// use SetAdvertise instead.
	NoAdvertise bool

	// ChunkSize is the size of each downloaded chunk. Default is to 64 KB.
	ChunkSize ChunkSize
}

// DownloadManifestOptions is used to retrieve a manifest.
type DownloadManifestOptions struct {
	// Private, if true, the manifest is fetched through the Mix transport.
	Private bool

	// NoAdvertise, if true, the dataset is neither announced to the DHT
	// nor served to other peers.
	// It is ignored when the manifest is already in the local node,
	// use SetAdvertise instead.
	NoAdvertise bool
}

// Manifest is the object containing the information of
// a file in Logos Storage.
type Manifest struct {
	// Cid is the content identifier over the network
	Cid string

	// TreeCid is the root of the merkle tree
	TreeCid string `json:"treeCid"`

	// DatasetSize is the total size of all blocks
	DatasetSize int `json:"datasetSize"`

	// BlockSize is the size of each contained block
	BlockSize int `json:"blockSize"`

	// Filename is the name of the file (optional)
	Filename string `json:"filename"`

	// Mimetype is the MIME type of the file (optional)
	Mimetype string `json:"mimetype"`

	// Protected datasets have erasure coded info
	Protected bool `json:"protected"`
}

// DownloadManifest retrieves the Logos Storage manifest from its cid.
// The session identifier is the cid, i.e you cannot have multiple
// sessions for a cid.
// A manifest fetched from the network is stored in the local node.
// Unless options.NoAdvertise is set, the node then announces the dataset
// to the DHT and serves it to peers.
func (node StorageNode) DownloadManifest(cid string, options DownloadManifestOptions) (Manifest, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	if C.cGoStorageDownloadManifest(node.ctx, cCid, C.bool(options.Private), C.bool(!options.NoAdvertise), bridge.resp) != C.RET_OK {
		return Manifest{}, bridge.callError("cGoStorageDownloadManifest")
	}

	val, err := bridge.wait()
	if err != nil {
		return Manifest{}, err
	}

	manifest := Manifest{Cid: cid}
	err = json.Unmarshal([]byte(val), &manifest)
	if err != nil {
		return Manifest{}, err
	}

	return manifest, nil
}

// DownloadStream download the data corresponding to a cid.
// If options.datasetSizeAuto is true, the manifest will be fetched first
// to get the dataset size.
// If options.filepath is set, the data will be written into that path.
// If options.writer is set, the data will be written into that writer.
// The options filepath and writer are not mutually exclusive, i.e you can write
// in different places in a same call.
//
// DownloadStream waits for the event of libstorage that comes after the last chunk.
// libstorage drops events when its event queue is full. Then DownloadStream waits
// until ctx is cancelled: pass a context that can be cancelled, e.g. with a timeout.
func (node StorageNode) DownloadStream(ctx context.Context, cid string, options DownloadStreamOptions) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	if options.DatasetSizeAuto {
		manifest, err := node.DownloadManifest(cid, DownloadManifestOptions{
			Private:     options.Private,
			NoAdvertise: options.NoAdvertise,
		})

		if err != nil {
			return err
		}

		options.DatasetSize = manifest.DatasetSize
	}

	// streamDone gets the on_download_done event, which comes after the last chunk.
	streamDone := make(chan error, 1)

	// writeErr keeps the first error of the Writer. DownloadStream returns it.
	var writeErr error

	total := 0
	onChunk := func(chunk []byte) {
		read := len(chunk)
		if read == 0 {
			return
		}

		if options.Writer != nil {
			w := options.Writer
			if _, err := w.Write(chunk); err != nil {
				if writeErr == nil {
					writeErr = err
				}

				if options.OnProgress != nil {
					options.OnProgress(0, 0, 0.0, err)
				}
			}
		}

		total += read

		if options.OnProgress != nil {
			var percent = 0.0
			if options.DatasetSize > 0 {
				percent = float64(total) / float64(options.DatasetSize) * 100.0
			}

			options.OnProgress(read, total, percent, nil)
		}
	}

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	err := node.DownloadInit(cid, DownloadInitOptions{
		ChunkSize:   options.ChunkSize,
		Local:       options.Local,
		Private:     options.Private,
		NoAdvertise: options.NoAdvertise,
	})
	if err != nil {
		return err
	}

	defer node.DownloadCancel(cid)

	node.events.addDownload(cid, downloadListener{
		onChunk: onChunk,
		onDone: func(err error) {
			// streamDone keeps one done event. A second done for the same cid,
			// from an old stream, is dropped: a blocked listener stops every
			// event of the node.
			select {
			case streamDone <- err:
			default:
			}
		},
	})
	defer node.events.removeDownload(cid)

	var cFilepath = C.CString(options.Filepath)
	defer C.free(unsafe.Pointer(cFilepath))

	if C.cGoStorageDownloadStream(node.ctx, cCid, options.ChunkSize.toSizeT(), cFilepath, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageDownloadStream")
	}

	// Create a done channel to signal the goroutine to stop
	// when the download is complete and avoid goroutine leaks.
	done := make(chan struct{})
	defer close(done)

	channelError := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			channelError <- node.DownloadCancel(cid)
		case <-done:
			// Nothing to do, download finished
		}
	}()

	_, err = bridge.wait()

	// The reply can come before the last chunks, so we wait for the done event.
	// We wait for it even after an error: otherwise its late events could reach
	// the next DownloadStream of the same cid.
	select {
	case doneErr := <-streamDone:
		if err == nil {
			err = doneErr
		}
	case <-ctx.Done():
	}

	// Extract the potential cancellation error
	var cancelError error
	select {
	case cancelError = <-channelError:
	default:
	}

	// After a cancel, libstorage can reply without error even if the file is
	// not complete. So we return ctx.Err() whenever ctx is cancelled.
	if ctx.Err() != nil {
		if cancelError != nil {
			return fmt.Errorf("context canceled: %v, but failed to cancel download session: %v", ctx.Err(), cancelError)
		}

		return ctx.Err()
	}

	// We got the done event, which comes after the last chunk,
	// so writeErr can't change any more.
	if err == nil {
		err = writeErr
	}

	return err
}

// DownloadInit initializes the download process for a specific CID.
// This method should be used if you want to manage the download session
// and the chunk downloads manually.
// A second DownloadInit for the same cid returns an error while the first one
// searches the network.
func (node StorageNode) DownloadInit(cid string, options DownloadInitOptions) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	var cLocal = C.bool(options.Local)

	if C.cGoStorageDownloadInit(node.ctx, cCid, options.ChunkSize.toSizeT(), cLocal, C.bool(options.Private), C.bool(!options.NoAdvertise), bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageDownloadInit")
	}

	_, err := bridge.wait()
	return err
}

// DownloadChunk downloads a chunk from its cid.
// You HAVE TO call `DownloadInit` before using this method.
// When using this method, you are managing at your own
// the total size downloaded (use DownloadManifest to get the
// datasetSize).
// When the download is complete, you need to call `StorageDownloadCancel`
// to free the resources.
func (node StorageNode) DownloadChunk(cid string) ([]byte, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	if C.cGoStorageDownloadChunk(node.ctx, cCid, bridge.resp) != C.RET_OK {
		return nil, bridge.callError("cGoStorageDownloadChunk")
	}

	chunk, err := bridge.wait()
	if err != nil {
		return nil, err
	}

	// An empty chunk means the end of the content
	if chunk == "" {
		return nil, nil
	}

	return []byte(chunk), nil
}

// DownloadCancel cancels a download session.
// It also stops a running DownloadStream of the same cid.
// While DownloadInit searches the network, DownloadCancel stops the search
// and DownloadInit returns an error.
func (node StorageNode) DownloadCancel(cid string) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	if C.cGoStorageDownloadCancel(node.ctx, cCid, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageDownloadCancel")
	}

	_, err := bridge.wait()
	return err
}
