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

   static int cGoStorageNameList(void* storageCtx, void* resp) {
      return storage_ctx_name_list((StorageCtx*) storageCtx, onStringReply, resp);
   }

   static int cGoStorageNameRefresh(void* storageCtx, char* nameKey, char* record, void* resp) {
      return storage_ctx_name_refresh((StorageCtx*) storageCtx, nameKey, record, onStringReply, resp);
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
import (
	"encoding/json"
	"unsafe"
)

// PublishedName is a name that the node publishes.
type PublishedName struct {
	// Label is the label given to NamePublish.
	Label string `json:"label"`

	// Cid is the dataset cid the name points to.
	Cid string `json:"cid"`

	// NameKey is the key of the name in the DHT.
	NameKey string `json:"nameKey"`
}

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

// NameList returns the names the node publishes.
func (node StorageNode) NameList() ([]PublishedName, error) {
	bridge := newBridgeCtx()
	defer bridge.free()

	if C.cGoStorageNameList(node.ctx, bridge.resp) != C.RET_OK {
		return nil, bridge.callError("cGoStorageNameList")
	}

	value, err := bridge.wait()
	if err != nil {
		return nil, err
	}

	var names []PublishedName
	err = json.Unmarshal([]byte(value), &names)
	return names, err
}

// NameRefresh advertises a signed name record in the DHT.
// The record is in base64url. It can be signed by another key than the node's key.
// The node doesn't store the record, so it doesn't advertise it again.
// The call fails when the record is not valid for the name key,
// when the node holds a newer one, or when no peer of the DHT stores it.
func (node StorageNode) NameRefresh(nameKey string, record string) error {
	bridge := newBridgeCtx()
	defer bridge.free()

	var cNameKey = C.CString(nameKey)
	defer C.free(unsafe.Pointer(cNameKey))

	var cRecord = C.CString(record)
	defer C.free(unsafe.Pointer(cRecord))

	if C.cGoStorageNameRefresh(node.ctx, cNameKey, cRecord, bridge.resp) != C.RET_OK {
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
