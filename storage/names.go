package storage

/*
   #include "bridge.h"
   #include <stdlib.h>

   static int cGoStorageNamePublish(void* storageCtx, char* label, char* cid, uint64_t seqnum, void* resp) {
      return storage_ctx_name_publish((StorageCtx*) storageCtx, label, cid, seqnum, onStringReply, resp);
   }

   static int cGoStorageNameStopPublishing(void* storageCtx, char* label, void* resp) {
      return storage_ctx_name_stop_publishing((StorageCtx*) storageCtx, label, onStringReply, resp);
   }

   static int cGoStorageNameRefresh(void* storageCtx, char* nameKey, void* resp) {
      return storage_ctx_name_refresh((StorageCtx*) storageCtx, nameKey, onStringReply, resp);
   }

   static int cGoStorageNameResolve(void* storageCtx, char* nameKey, void* resp) {
      return storage_ctx_name_resolve((StorageCtx*) storageCtx, nameKey, onStringReply, resp);
   }

   static int cGoStorageNameIsKey(void* storageCtx, char* nameKey, void* resp) {
      return storage_ctx_name_is_key((StorageCtx*) storageCtx, nameKey, onStringReply, resp);
   }

   static int cGoStorageNameResolveKey(void* storageCtx, char* peerId, char* label, void* resp) {
      return storage_ctx_name_resolve_key((StorageCtx*) storageCtx, peerId, label, onStringReply, resp);
   }
*/
import "C"
import "unsafe"

// NamePublish signs a name record that points the label to the cid,
// stores it and advertises it in the DHT. It returns the name key.
// The label is a UTF-8 string of 1 to 256 bytes.
// A seqnum of 0 means the current Unix time in seconds.
// The call fails when seqnum is lower than the one of the stored name record,
// or equal to it with another cid.
// The call succeeds once the name record is stored, even if the DHT doesn't take it.
// The node advertises the name record again every 4 hours and after a restart.
// The name record expires after 8 hours.
func (node StorageNode) NamePublish(label string, cid string, seqnum uint64) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cLabel = C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))

	var cCid = C.CString(cid)
	defer C.free(unsafe.Pointer(cCid))

	if C.cGoStorageNamePublish(node.ctx, cLabel, cCid, C.uint64_t(seqnum), bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageNamePublish")
	}

	return bridge.wait()
}

// NameStopPublishing deletes the stored name record of the label,
// so the node stops advertising it.
// The name record stays in the DHT until it expires.
func (node StorageNode) NameStopPublishing(label string) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cLabel = C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))

	if C.cGoStorageNameStopPublishing(node.ctx, cLabel, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageNameStopPublishing")
	}

	_, err := bridge.wait()
	return err
}

// NameRefresh reads the name record of the name key in the DHT
// and advertises it again, unchanged. Any node can refresh any name.
// The call fails when the DHT doesn't have a name record for the name key.
// It also fails when no peer of the DHT stores the name record again.
func (node StorageNode) NameRefresh(nameKey string) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cNameKey = C.CString(nameKey)
	defer C.free(unsafe.Pointer(cNameKey))

	if C.cGoStorageNameRefresh(node.ctx, cNameKey, bridge.resp) != C.RET_OK {
		return bridge.callError("cGoStorageNameRefresh")
	}

	_, err := bridge.wait()
	return err
}

// NameResolve reads the name record of the name key in the DHT
// and returns its cid.
// It returns an empty string when the DHT doesn't have a name record.
func (node StorageNode) NameResolve(nameKey string) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cNameKey = C.CString(nameKey)
	defer C.free(unsafe.Pointer(cNameKey))

	if C.cGoStorageNameResolve(node.ctx, cNameKey, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageNameResolve")
	}

	return bridge.wait()
}

// NameIsKey reports whether the string is a name key.
// It doesn't use the DHT. A dataset cid is not a name key.
func (node StorageNode) NameIsKey(nameKey string) (bool, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cNameKey = C.CString(nameKey)
	defer C.free(unsafe.Pointer(cNameKey))

	if C.cGoStorageNameIsKey(node.ctx, cNameKey, bridge.resp) != C.RET_OK {
		return false, bridge.callError("cGoStorageNameIsKey")
	}

	result, err := bridge.wait()
	return result == "true", err
}

// NameResolveKey returns the cid that the peer publishes for the label.
// It returns an empty string when the DHT doesn't have a name record.
func (node StorageNode) NameResolveKey(peerId string, label string) (string, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cPeerId = C.CString(peerId)
	defer C.free(unsafe.Pointer(cPeerId))

	var cLabel = C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))

	if C.cGoStorageNameResolveKey(node.ctx, cPeerId, cLabel, bridge.resp) != C.RET_OK {
		return "", bridge.callError("cGoStorageNameResolveKey")
	}

	return bridge.wait()
}
