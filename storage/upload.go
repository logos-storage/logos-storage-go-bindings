package storage

/*
   #include "bridge.h"
   #include <stdlib.h>

   static int cGoStorageUploadInit(void* storageCtx, char* filepath, size_t chunkSize, bool advertise, void* resp) {
      return storage_ctx_upload_init((StorageCtx*) storageCtx, filepath, chunkSize, advertise, onStringReply, resp);
   }

   static int cGoStorageUploadChunk(void* storageCtx, char* sessionId, const uint8_t* chunk, size_t len, void* resp) {
      NimFfiBytes data = { (uint8_t*) chunk, len };
      return storage_ctx_upload_chunk((StorageCtx*) storageCtx, sessionId, &data, onStringReply, resp);
   }

   static int cGoStorageUploadFinalize(void* storageCtx, char* sessionId, void* resp) {
      return storage_ctx_upload_finalize((StorageCtx*) storageCtx, sessionId, onStringReply, resp);
   }

   static int cGoStorageUploadCancel(void* storageCtx, char* sessionId, void* resp) {
      return storage_ctx_upload_cancel((StorageCtx*) storageCtx, sessionId, onStringReply, resp);
   }

   static int cGoStorageUploadFile(void* storageCtx, char* sessionId, void* resp) {
      return storage_ctx_upload_file((StorageCtx*) storageCtx, sessionId, onStringReply, resp);
   }
*/
import "C"
import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"unsafe"
)

const defaultBlockSize = 1024 * 64

type OnUploadProgressFunc func(read, total int, percent float64, err error)

type UploadOptions struct {
	// Filepath can be the full path when using UploadFile
	// otherwise the file name.
	// It is used to detect the mimetype.
	Filepath string

	// ChunkSize is the size of each upload chunk, passed as `blockSize` to the Logos Storage node
	// store. Default is to 64 KB.
	// It must be a power of two between 4 KiB and 512 KiB.
	ChunkSize ChunkSize

	// NoAdvertise, if true, the dataset is neither announced to the DHT
	// nor served to other peers.
	NoAdvertise bool

	// OnProgress is a callback function that is called after each chunk is uploaded with:
	//   - read: the number of bytes read in the last chunk.
	//   - total: the total number of bytes read so far.
	//   - percent: the percentage of the total file size that has been uploaded. It is
	//     determined from a `stat` call if it is a file and from the length of the buffer
	// 	   if it is a buffer. Otherwise, it is 0.
	//   - err: an error, if one occurred.
	//
	// If the chunk size is more than the `chunkSize` parameter, the callback is called
	// after the block is actually stored in the block store. Otherwise, it is called
	// after the chunk is sent to the stream.
	OnProgress OnUploadProgressFunc
}

func getReaderSize(r io.Reader) int64 {
	switch v := r.(type) {
	case *os.File:
		stat, err := v.Stat()
		if err != nil {
			return 0
		}
		return stat.Size()
	case *bytes.Buffer:
		return int64(v.Len())
	default:
		return 0
	}
}

// UploadInit initializes a new upload session.
// It returns a session ID that can be used for subsequent upload operations.
// This function is called by UploadReader and UploadFile internally.
// You should use this function only if you need to manage the upload session manually.
func (node StorageNode) UploadInit(options *UploadOptions) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cFilename = C.CString(options.Filepath)
	defer C.free(unsafe.Pointer(cFilename))

	if C.cGoStorageUploadInit(node.ctx, cFilename, options.ChunkSize.toSizeT(), C.bool(!options.NoAdvertise), bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageUploadInit")
	}

	return bridge.wait()
}

// UploadChunk uploads a chunk of data to the Logos Storage node.
// It takes the session ID returned by UploadInit
// and a byte slice containing the chunk data.
// This function is called by UploadReader internally.
// You should use this function only if you need to manage the upload session manually.
func (node StorageNode) UploadChunk(sessionId string, chunk []byte) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cSessionId = C.CString(sessionId)
	defer C.free(unsafe.Pointer(cSessionId))

	var cChunkPtr *C.uint8_t
	if len(chunk) > 0 {
		cChunkPtr = (*C.uint8_t)(unsafe.Pointer(&chunk[0]))
	}

	if C.cGoStorageUploadChunk(node.ctx, cSessionId, cChunkPtr, C.size_t(len(chunk)), bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageUploadChunk")
	}

	_, err := bridge.wait()
	return err
}

// UploadFinalize finalizes the upload session and returns the CID of the uploaded file.
// It takes the session ID returned by UploadInit.
// This function is called by UploadReader and UploadFile internally.
// You should use this function only if you need to manage the upload session manually.
func (node StorageNode) UploadFinalize(sessionId string) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cSessionId = C.CString(sessionId)
	defer C.free(unsafe.Pointer(cSessionId))

	if C.cGoStorageUploadFinalize(node.ctx, cSessionId, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageUploadFinalize")
	}

	return bridge.wait()
}

// UploadCancel cancels an ongoing upload session.
// It can be only if the upload session is managed manually.
// It doesn't work with UploadFile.
func (node StorageNode) UploadCancel(sessionId string) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cSessionId = C.CString(sessionId)
	defer C.free(unsafe.Pointer(cSessionId))

	if C.cGoStorageUploadCancel(node.ctx, cSessionId, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageUploadCancel")
	}

	_, err := bridge.wait()
	return err
}

// UploadReader uploads data from an io.Reader to the Logos Storage node.
// It takes the upload options and the reader as parameters.
// It returns the CID of the uploaded file or an error.
//
// Internally, it calls:
// - UploadInit to create the upload session.
// - UploadChunk to upload a chunk to storage.
// - UploadFinalize to finalize the upload session.
// - UploadCancel if an error occurs.
func (node StorageNode) UploadReader(ctx context.Context, options UploadOptions, r io.Reader) (string, error) {
	sessionId, err := node.UploadInit(&options)
	if err != nil {
		return "", err
	}
	defer node.UploadCancel(sessionId)

	buf := make([]byte, options.ChunkSize.valOrDefault())
	total := 0

	var size int64
	if options.OnProgress != nil {
		size = getReaderSize(r)
	}

	for {
		select {
		case <-ctx.Done():
			if cancelErr := node.UploadCancel(sessionId); cancelErr != nil {
				return "", fmt.Errorf("upload canceled: %v, but failed to cancel upload session: %v", ctx.Err(), cancelErr)
			}
			return "", ctx.Err()
		default:
			// continue
		}

		n, err := r.Read(buf)
		if err == io.EOF {
			break
		}

		if err != nil {
			if cancelErr := node.UploadCancel(sessionId); cancelErr != nil {
				return "", fmt.Errorf("failed to upload chunk %v and failed to cancel upload session %v", err, cancelErr)
			}

			return "", err
		}

		if n == 0 {
			break
		}

		if err := node.UploadChunk(sessionId, buf[:n]); err != nil {
			if cancelErr := node.UploadCancel(sessionId); cancelErr != nil {
				return "", fmt.Errorf("failed to upload chunk %v and failed to cancel upload session %v", err, cancelErr)
			}

			return "", err
		}

		total += n
		if options.OnProgress != nil && size > 0 {
			percent := float64(total) / float64(size) * 100.0
			// The last block could be a bit over the size due to padding
			// on the chunk size.
			if percent > 100.0 {
				percent = 100.0
			}
			options.OnProgress(n, total, percent, nil)
		} else if options.OnProgress != nil {
			options.OnProgress(n, total, 0, nil)
		}
	}

	return node.UploadFinalize(sessionId)
}

// UploadReaderAsync is the asynchronous version of UploadReader using a goroutine.
func (node StorageNode) UploadReaderAsync(ctx context.Context, options UploadOptions, r io.Reader, onDone func(cid string, err error)) {
	go func() {
		cid, err := node.UploadReader(ctx, options, r)
		onDone(cid, err)
	}()
}

// UploadFile uploads a file to the Logos Storage node.
// It takes the upload options as parameter.
// It returns the CID of the uploaded file or an error.
//
// The options parameter contains the following fields:
// - filepath: the full path of the file to upload.
// - chunkSize: the size of each upload chunk, passed as `blockSize` to the Logos Storage node
// store. Default is to 64 KB.
// - onProgress: a callback function that is called after each chunk is uploaded with:
//   - read: the number of bytes read in the last chunk.
//   - total: the total number of bytes read so far.
//   - percent: the percentage of the total file size that has been uploaded. It is
//     determined from a `stat` call.
//   - err: an error, if one occurred.
//
// The callback is called after each block is stored in the block store.
//
// With onProgress, UploadFile waits for the progress events of libstorage.
// libstorage drops events when its event queue is full. Then UploadFile waits
// until ctx is cancelled: pass a context that can be cancelled, e.g. with a timeout.
//
// Internally, it calls UploadInit to create the upload session.
func (node StorageNode) UploadFile(ctx context.Context, options UploadOptions) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var onProgress func(storedBytes int)

	// The progress comes as events, and the last events can come after
	// the reply. progressDone is closed when the progress reaches the
	// file size, so UploadFile returns after the last OnProgress call.
	var progressDone chan struct{}

	if options.OnProgress != nil {
		stat, err := os.Stat(options.Filepath)
		if err != nil {
			return "", err
		}

		size := stat.Size()
		total := 0

		if size > 0 {
			progressDone = make(chan struct{})
			reached := false

			onProgress = func(read int) {
				if read == 0 {
					return
				}

				total += read
				percent := float64(total) / float64(size) * 100.0
				// The last block could be a bit over the size due to padding
				// on the chunk size.
				if percent > 100.0 {
					percent = 100.0
				}

				options.OnProgress(read, min(total, int(size)), percent, nil)

				if !reached && int64(total) >= size {
					reached = true
					close(progressDone)
				}
			}
		}
	}

	sessionId, err := node.UploadInit(&options)
	if err != nil {
		return "", err
	}
	defer node.UploadCancel(sessionId)

	if onProgress != nil {
		node.events.addUpload(sessionId, onProgress)
		defer node.events.removeUpload(sessionId)
	}

	var cSessionId = C.CString(sessionId)
	defer C.free(unsafe.Pointer(cSessionId))

	if C.cGoStorageUploadFile(node.ctx, cSessionId, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageUploadFile")
	}

	// Create a done channel to signal the goroutine to stop
	// when the download is complete and avoid goroutine leaks.
	done := make(chan struct{})
	defer close(done)

	channelError := make(chan error, 1)
	go func() {
		select {
		case <-ctx.Done():
			channelError <- node.UploadCancel(sessionId)
		case <-done:
			// Nothing to do, upload finished
		}
	}()

	_, err = bridge.wait()

	// Extract the potential cancellation error
	var cancelErr error
	select {
	case cancelErr = <-channelError:
	default:
	}

	if err != nil {
		if cancelErr != nil {
			return "", fmt.Errorf("context canceled: %v, but failed to cancel upload session: %v", ctx.Err(), cancelErr)
		}

		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return "", err
	}

	if progressDone != nil {
		select {
		case <-progressDone:
		case <-ctx.Done():
		}
	}

	// Like DownloadStream, we return ctx.Err() whenever ctx is cancelled,
	// even if the upload is complete.
	if ctx.Err() != nil {
		if cancelErr != nil {
			return "", fmt.Errorf("context canceled: %v, but failed to cancel upload session: %v", ctx.Err(), cancelErr)
		}

		return "", ctx.Err()
	}

	return bridge.result, nil
}

// UploadFileAsync is the asynchronous version of UploadFile using a goroutine.
func (node StorageNode) UploadFileAsync(ctx context.Context, options UploadOptions, onDone func(cid string, err error)) {
	go func() {
		cid, err := node.UploadFile(ctx, options)
		onDone(cid, err)
	}()
}
