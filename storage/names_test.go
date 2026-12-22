package storage

import (
	"slices"
	"testing"
)

// A name record signed with a throwaway key. It expires in 100 years.
// It comes from tests/cbindings/refresh_record.h in Logos Storage Nim.
const (
	refreshNameKey = "zE2PfUh7A1Zr2sF1VbvfCR6yDoqjqyMvG45k2J7t7Mox6J18soFm"
	refreshRecord  = "CiUIAhIhAroQyCU4-gAT2oqn7BbRQVm6m--2-YNWlIid3qrqsebGEgOFmgMaYaVndmVyc2lvbgFlbGFiZWxncmVmcmVzaGNjaWRYJgGBmgMSIO8-e1YFCmbdPL52jdlUvYYsiJjPfnXDtqvBJDSAvLwNZnNlcW51bQFqZXhwaXJhdGlvbsEbAAAAAScFTsgqRjBEAiB4tZDYW7BaT3YfC584JqBBM22e_GkWAba4Lh7novhvYAIgYm9-qYV8YwQ-YYiTtwFGVQFeov5sFLomH0qaAiZXP3o"
)

func TestNamePublish(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	nameKey, err := storage.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	isKey, err := storage.NameIsKey(nameKey)
	if err != nil {
		t.Fatal(err)
	}
	if !isKey {
		t.Fatalf("expected %q to be a name key", nameKey)
	}
}

func TestNameIsKeyWithDatasetCid(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	isKey, err := storage.NameIsKey(cid)
	if err != nil {
		t.Fatal(err)
	}
	if isKey {
		t.Fatal("expected a dataset cid to not be a name key")
	}
}

func TestNameStopPublishing(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	if _, err := storage.NamePublish("hello", cid, 0); err != nil {
		t.Fatal(err)
	}

	if err := storage.NameStopPublishing("hello"); err != nil {
		t.Fatal(err)
	}
}

func TestNameResolve(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	nameKey, err := node1.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := node2.NameResolve(nameKey)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != cid {
		t.Fatalf("expected cid %q, got %q", cid, resolved)
	}
}

func TestNameResolveKey(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	if _, err := node1.NamePublish("hello", cid, 0); err != nil {
		t.Fatal(err)
	}

	peerId, err := node1.PeerId()
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := node2.NameResolveKey(peerId, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if resolved != cid {
		t.Fatalf("expected cid %q, got %q", cid, resolved)
	}
}

func TestNameList(t *testing.T) {
	storage := newStorageNode(t)

	cid, _ := uploadHelper(t, storage)

	nameKey, err := storage.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	names, err := storage.NameList()
	if err != nil {
		t.Fatal(err)
	}

	expected := []PublishedName{{Label: "hello", Cid: cid, NameKey: nameKey}}
	if !slices.Equal(names, expected) {
		t.Fatalf("expected names %v, got %v", expected, names)
	}
}

func TestNameRefresh(t *testing.T) {
	_, node2 := twoNodesHelper(t)

	if err := node2.NameRefresh(refreshNameKey, refreshRecord); err != nil {
		t.Fatal(err)
	}
}

func TestNameRefreshWithAnotherNameKey(t *testing.T) {
	node1, node2 := twoNodesHelper(t)

	cid, _ := uploadHelper(t, node1)

	nameKey, err := node1.NamePublish("hello", cid, 0)
	if err != nil {
		t.Fatal(err)
	}

	if err := node2.NameRefresh(nameKey, refreshRecord); err == nil {
		t.Fatal("expected an error for a record signed for another name key")
	}
}
