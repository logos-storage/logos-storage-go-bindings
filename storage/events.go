package storage

/*
   #include "bridge.h"

   static uint64_t cGoStorageAddUploadProgressListener(void* storageCtx, uintptr_t h) {
       return storage_ctx_add_on_upload_progress_listener((StorageCtx*) storageCtx, onUploadProgressEvent, (void*) h);
   }

   static uint64_t cGoStorageAddDownloadChunkListener(void* storageCtx, uintptr_t h) {
       return storage_ctx_add_on_download_chunk_listener((StorageCtx*) storageCtx, onDownloadChunkEvent, (void*) h);
   }

   static uint64_t cGoStorageAddDownloadDoneListener(void* storageCtx, uintptr_t h) {
       return storage_ctx_add_on_download_done_listener((StorageCtx*) storageCtx, onDownloadDoneEvent, (void*) h);
   }
*/
import "C"
import (
	"errors"
	"runtime/cgo"
	"sync"
	"unsafe"
)

// downloadListener receives the events of a DownloadStream call.
type downloadListener struct {
	onChunk func(chunk []byte)
	onDone  func(err error)
}

// nodeEvents receives the events of a node.
// libstorage sends the events to the whole node, not to a call.
// nodeEvents gives each event to the call it belongs to: an upload
// is found by its session id, a download by its cid.
type nodeEvents struct {
	h cgo.Handle
	// mu is held during the listener calls too. So once removeUpload or
	// removeDownload returns, the listener doesn't run any more.
	mu        sync.Mutex
	uploads   map[string]func(storedBytes int)
	downloads map[string]downloadListener
}

// listenEvents registers the event listeners on the node context.
// On error, the caller destroys the context and then calls free.
func listenEvents(ctx unsafe.Pointer) (*nodeEvents, error) {
	events := &nodeEvents{
		uploads:   make(map[string]func(storedBytes int)),
		downloads: make(map[string]downloadListener),
	}
	events.h = cgo.NewHandle(events)
	h := C.uintptr_t(uintptr(events.h))

	if C.cGoStorageAddUploadProgressListener(ctx, h) == 0 {
		return events, errors.New("failed to listen to the upload progress events")
	}

	if C.cGoStorageAddDownloadChunkListener(ctx, h) == 0 {
		return events, errors.New("failed to listen to the download chunk events")
	}

	if C.cGoStorageAddDownloadDoneListener(ctx, h) == 0 {
		return events, errors.New("failed to listen to the download done events")
	}

	return events, nil
}

// free releases the handle. Call it only once the node context is destroyed:
// the node doesn't send any event after that.
func (e *nodeEvents) free() {
	e.h.Delete()
}

func (e *nodeEvents) addUpload(sessionId string, onProgress func(storedBytes int)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.uploads[sessionId] = onProgress
}

func (e *nodeEvents) removeUpload(sessionId string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.uploads, sessionId)
}

func (e *nodeEvents) addDownload(cid string, listener downloadListener) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.downloads[cid] = listener
}

func (e *nodeEvents) removeDownload(cid string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.downloads, cid)
}

func eventsFromHandle(h C.uintptr_t) *nodeEvents {
	events, ok := cgo.Handle(uintptr(h)).Value().(*nodeEvents)
	if !ok {
		return nil
	}
	return events
}

// goOnUploadProgress receives the on_upload_progress event:
// UploadFile stored a block of storedBytes bytes.
//
//export goOnUploadProgress
func goOnUploadProgress(sessionId *C.char, storedBytes C.int64_t, h C.uintptr_t) {
	events := eventsFromHandle(h)
	if events == nil {
		return
	}

	events.mu.Lock()
	defer events.mu.Unlock()

	onProgress := events.uploads[C.GoString(sessionId)]
	if onProgress != nil {
		onProgress(int(storedBytes))
	}
}

// goOnDownloadChunk receives the on_download_chunk event:
// DownloadStream read a chunk.
//
//export goOnDownloadChunk
func goOnDownloadChunk(cid *C.char, data *C.uint8_t, len C.size_t, h C.uintptr_t) {
	events := eventsFromHandle(h)
	if events == nil {
		return
	}

	events.mu.Lock()
	defer events.mu.Unlock()

	listener, ok := events.downloads[C.GoString(cid)]
	if ok && listener.onChunk != nil {
		listener.onChunk(C.GoBytes(unsafe.Pointer(data), C.int(len)))
	}
}

// goOnDownloadDone receives the on_download_done event:
// DownloadStream sent its last chunk. An empty error means success.
//
//export goOnDownloadDone
func goOnDownloadDone(cid *C.char, errMsg *C.char, h C.uintptr_t) {
	events := eventsFromHandle(h)
	if events == nil {
		return
	}

	events.mu.Lock()
	defer events.mu.Unlock()

	listener, ok := events.downloads[C.GoString(cid)]
	if !ok || listener.onDone == nil {
		return
	}

	if msg := C.GoString(errMsg); msg != "" {
		listener.onDone(errors.New(msg))
	} else {
		listener.onDone(nil)
	}
}
