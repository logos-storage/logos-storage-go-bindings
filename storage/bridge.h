#pragma once

#include <stdbool.h>
#include <stdint.h>
#include "libstorage.h"

typedef struct {
    int ret;
    char* msg;
    size_t len;
    uintptr_t h;
    // The context of the created node, set by onCreateReply
    StorageCtx* ctx;
} Resp;

extern void callback(int ret, char* msg, size_t len, void* resp);

// Go functions that receive the node events, see events.go
extern void goOnUploadProgress(char* sessionId, int64_t storedBytes, uintptr_t h);
extern void goOnDownloadChunk(char* cid, uint8_t* data, size_t len, uintptr_t h);
extern void goOnDownloadDone(char* cid, char* error, uintptr_t h);

// Callbacks given to the storage_ctx_* calls, see bridge.c
void onCreateReply(int errCode, StorageCtx* ctx, const char* errMsg, void* resp);
void onStringReply(int errCode, const char* const* reply, const char* errMsg, void* resp);
void onBytesReply(int errCode, const NimFfiBytes* reply, const char* errMsg, void* resp);
void onUploadProgressEvent(const OnUploadProgressPayload* evt, void* userData);
void onDownloadChunkEvent(const OnDownloadChunkPayload* evt, void* userData);
void onDownloadDoneEvent(const OnDownloadDonePayload* evt, void* userData);
