#include <string.h>
#include "bridge.h"

// libstorage owns the reply and the error message only during the callback.
// The Go callback copies them before it returns.

static void replyError(const char* errMsg, void* resp) {
    const char* msg = errMsg != NULL ? errMsg : "";
    callback(RET_ERR, (char*) msg, strlen(msg), resp);
}

void onCreateReply(int errCode, StorageCtx* ctx, const char* errMsg, void* resp) {
    if (errCode != RET_OK) {
        replyError(errMsg, resp);
        return;
    }

    ((Resp*) resp)->ctx = ctx;
    callback(RET_OK, "", 0, resp);
}

void onStringReply(int errCode, const char* const* reply, const char* errMsg, void* resp) {
    if (errCode != RET_OK) {
        replyError(errMsg, resp);
        return;
    }

    const char* msg = (reply != NULL && *reply != NULL) ? *reply : "";
    callback(RET_OK, (char*) msg, strlen(msg), resp);
}

void onBytesReply(int errCode, const NimFfiBytes* reply, const char* errMsg, void* resp) {
    if (errCode != RET_OK) {
        replyError(errMsg, resp);
        return;
    }

    if (reply == NULL || reply->data == NULL) {
        callback(RET_OK, "", 0, resp);
        return;
    }

    callback(RET_OK, (char*) reply->data, reply->len, resp);
}

void onUploadProgressEvent(const OnUploadProgressPayload* evt, void* userData) {
    goOnUploadProgress((char*) evt->sessionId, evt->storedBytes, (uintptr_t) userData);
}

void onDownloadChunkEvent(const OnDownloadChunkPayload* evt, void* userData) {
    goOnDownloadChunk((char*) evt->cid, evt->data.data, evt->data.len, (uintptr_t) userData);
}

void onDownloadDoneEvent(const OnDownloadDonePayload* evt, void* userData) {
    goOnDownloadDone((char*) evt->cid, (char*) evt->error, (uintptr_t) userData);
}
