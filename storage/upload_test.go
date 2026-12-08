package storage

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const expectedCID = "zDvZRwzmAvGXfZyfdvz1FMD89V4yDXLCPW8NcfQk3wSN55Z3AfYd"

func TestUploadReader(t *testing.T) {
	storage := newStorageNode(t)
	totalBytes := 0
	finalPercent := 0.0

	buf := bytes.NewBuffer([]byte("Hello World!"))
	len := buf.Len()
	cid, err := storage.UploadReader(context.Background(), UploadOptions{Filepath: "hello.txt", OnProgress: func(read, total int, percent float64, err error) {
		if err != nil {
			log.Fatalf("Error happened during upload: %v\n", err)
		}

		totalBytes = total
		finalPercent = percent
	}}, buf)

	if err != nil {
		t.Fatalf("UploadReader failed: %v", err)
	}

	if cid != expectedCID {
		t.Fatalf("UploadReader returned %s but expected %s", cid, expectedCID)
	}

	if totalBytes != len {
		t.Fatalf("UploadReader progress callback read %d bytes but expected %d", totalBytes, len)
	}

	if finalPercent != 100.0 {
		t.Fatalf("UploadReader progress callback final percent %.2f but expected 100.0", finalPercent)
	}
}

func TestUploadReaderCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	storage := newStorageNode(t)
	buf := bytes.NewBuffer(make([]byte, 1024*1024*10))

	channelErr := make(chan error, 1)
	go func() {
		_, e := storage.UploadReader(ctx, UploadOptions{Filepath: "hello.txt"}, buf)
		channelErr <- e
	}()

	cancel()
	err := <-channelErr

	if err == nil {
		t.Fatal("UploadReader should have been canceled")
	}

	if err.Error() != context.Canceled.Error() {
		t.Fatalf("UploadReader returned unexpected error: %v expected %v", err, context.Canceled)
	}
}

func TestUploadFile(t *testing.T) {
	storage := newStorageNode(t)
	totalBytes := 0
	finalPercent := 0.0

	stat, err := os.Stat("./testdata/hello.txt")
	if err != nil {
		log.Fatalf("Error happened during file stat: %v\n", err)
	}

	options := UploadOptions{Filepath: "./testdata/hello.txt", OnProgress: func(read, total int, percent float64, err error) {
		if err != nil {
			log.Fatalf("Error happened during upload: %v\n", err)
		}

		totalBytes = total
		finalPercent = percent
	}}

	cid, err := storage.UploadFile(context.Background(), options)
	if err != nil {
		t.Fatalf("UploadReader failed: %v", err)
	}

	if cid != expectedCID {
		t.Fatalf("UploadReader returned %s but expected %s", cid, expectedCID)
	}

	if totalBytes != int(stat.Size()) {
		t.Fatalf("UploadReader progress callback read %d bytes but expected %d", totalBytes, int(stat.Size()))
	}

	if finalPercent != 100.0 {
		t.Fatalf("UploadReader progress callback final percent %.2f but expected 100.0", finalPercent)
	}
}

// The total of OnProgress is the number of bytes read so far, not the file size.
func TestUploadFileProgressTotal(t *testing.T) {
	storage := newStorageNode(t)

	// Two full blocks of 64 KiB and a last block of 100 bytes.
	size := 2*65536 + 100
	path := filepath.Join(t.TempDir(), "three_blocks.bin")
	if err := os.WriteFile(path, make([]byte, size), 0644); err != nil {
		t.Fatalf("Failed to write the file: %v", err)
	}

	totals := []int{}
	options := UploadOptions{Filepath: path, OnProgress: func(read, total int, percent float64, err error) {
		if err != nil {
			t.Errorf("Error happened during upload: %v", err)
		}

		totals = append(totals, total)
	}}

	if _, err := storage.UploadFile(context.Background(), options); err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}

	expected := []int{65536, 131072, size}
	if !slices.Equal(totals, expected) {
		t.Fatalf("UploadFile progress totals are %v but expected %v", totals, expected)
	}
}

func TestUploadFileCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	tmpFile, err := os.Create(os.TempDir() + "/large_file.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	largeContent := make([]byte, 1024*1024*50)
	if _, err := tmpFile.Write(largeContent); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	storage := newStorageNode(t)

	channelError := make(chan error, 1)
	go func() {
		_, err := storage.UploadFile(ctx, UploadOptions{Filepath: tmpFile.Name()})
		channelError <- err
	}()

	cancel()
	err = <-channelError

	if err == nil {
		t.Fatal("UploadFile should have been canceled")
	}

	if err.Error() != context.Canceled.Error() {
		t.Fatalf("UploadFile returned unexpected error: %v", err)
	}
}

func TestUploadFileNoProgress(t *testing.T) {
	storage := newStorageNode(t)

	options := UploadOptions{Filepath: "./testdata/doesnt_exist.txt"}

	cid, err := storage.UploadFile(context.Background(), options)
	if err == nil {
		t.Fatalf("UploadReader should have failed")
	}

	if cid != "" {
		t.Fatalf("Cid should be empty but got %s", cid)
	}
}

func TestManualUpload(t *testing.T) {
	storage := newStorageNode(t)

	sessionId, err := storage.UploadInit(&UploadOptions{Filepath: "hello.txt"})
	if err != nil {
		log.Fatal("Error happened:", err.Error())
	}

	err = storage.UploadChunk(sessionId, []byte("Hello "))
	if err != nil {
		log.Fatal("Error happened:", err.Error())
	}

	err = storage.UploadChunk(sessionId, []byte("World!"))
	if err != nil {
		log.Fatal("Error happened:", err.Error())
	}

	cid, err := storage.UploadFinalize(sessionId)
	if err != nil {
		log.Fatal("Error happened:", err.Error())
	}

	if cid != expectedCID {
		t.Fatalf("UploadReader returned %s but expected %s", cid, expectedCID)
	}
}

func TestUploadNoAdvertise(t *testing.T) {
	storage := newStorageNode(t)

	buf := bytes.NewBuffer([]byte("Hello World!"))
	cid, err := storage.UploadReader(context.Background(), UploadOptions{Filepath: "hello.txt", NoAdvertise: true}, buf)
	if err != nil {
		t.Fatalf("UploadReader failed: %v", err)
	}

	advertised, err := storage.GetAdvertise(cid)
	if err != nil {
		t.Fatal(err)
	}
	if advertised {
		t.Fatal("expected cid to not be advertised")
	}
}
